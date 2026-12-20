package server

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/heartleo/zlib/internal/config"
)

const cookieName = "zlib_web"
const lifetime = 12 * time.Hour

type Password struct{ Salt, Hash string }

func random() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func derive(password, salt string) string {
	key, err := pbkdf2.Key(sha256.New, password, []byte(salt), 600000, 32)
	if err != nil {
		return ""
	}
	return base64.RawStdEncoding.EncodeToString(key)
}

func NewPassword(password string) (Password, error) {
	if len(password) < 12 || len(password) > 256 || strings.TrimSpace(password) == "" {
		return Password{}, errors.New("password length")
	}
	salt := random()
	return Password{salt, derive(password, salt)}, nil
}

func equal(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

func (p Password) Match(v string) bool {
	return p.Hash != "" && len(v) <= 256 && equal(p.Hash, derive(v, p.Salt))
}

type session struct {
	csrf  string
	until time.Time
}

type auth struct {
	mu       sync.Mutex
	admin    Password
	token    string
	sessions map[string]session
	failures map[string][]time.Time
	work     chan struct{}
}

func newAuth(out io.Writer) (*auth, error) {
	a := &auth{sessions: make(map[string]session), failures: make(map[string][]time.Time), work: make(chan struct{}, 4)}
	if err := config.ReadWeb("admin", &a.admin); err != nil {
		return nil, err
	}
	if a.admin.Hash == "" {
		a.token = random()
		fmt.Fprintln(out, "One-time setup token:", a.token)
	}
	return a, nil
}

func (a *auth) allow(r *http.Request, scope string) bool {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	key := scope + host
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for k, times := range a.failures {
		if now.Sub(times[len(times)-1]) >= time.Minute {
			delete(a.failures, k)
		}
	}
	times := a.failures[key]
	for len(times) > 0 && now.Sub(times[0]) >= time.Minute {
		times = times[1:]
	}
	if len(times) >= 8 || len(a.failures) >= 1024 {
		return false
	}
	a.failures[key] = append(times, now)
	return true
}

func (a *auth) current(r *http.Request) (string, session) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return "", session{}
	}
	s, ok := a.sessions[c.Value]
	if !ok || !time.Now().Before(s.until) {
		delete(a.sessions, c.Value)
		return "", session{}
	}
	return c.Value, s
}

func (a *auth) status(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	id, s := a.current(r)
	resp := map[string]any{"setup": a.admin.Hash == "", "authenticated": id != ""}
	if id != "" {
		resp["csrf"] = s.csrf
		resp["expires"] = s.until
		resp["sessions"] = len(a.sessions)
	}
	JSON(w, resp)
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, id string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: id, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Secure: r.TLS != nil || strings.HasPrefix(r.Header.Get("Origin"), "https://"),
	})
}

func (a *auth) issue(w http.ResponseWriter, r *http.Request) {
	for id, s := range a.sessions {
		if s.until.Before(time.Now()) {
			delete(a.sessions, id)
		}
	}
	if len(a.sessions) >= 32 {
		clear(a.sessions)
	}
	id := random()
	a.sessions[id] = session{random(), time.Now().Add(lifetime)}
	setSessionCookie(w, r, id, int(lifetime.Seconds()))
	JSON(w, true)
}

func (a *auth) login(w http.ResponseWriter, r *http.Request) {
	if !a.allow(r, "web") {
		Fail(w, 429, "rate_limited")
		return
	}
	var v struct{ Token, Password string }
	if !Read(w, r, &v) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.admin.Hash == "" {
		if a.token == "" || !equal(a.token, v.Token) {
			Fail(w, 401, "invalid_login")
			return
		}
		p, err := NewPassword(v.Password)
		if err != nil {
			Fail(w, 400, "password_length")
			return
		}
		if config.SaveWeb("admin", p) != nil {
			Fail(w, 500, "save_failed")
			return
		}
		a.admin = p
		a.token = ""
	} else if !a.admin.Match(v.Password) {
		Fail(w, 401, "invalid_login")
		return
	}
	a.issue(w, r)
}

func (a *auth) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		id, s := a.current(r)
		a.mu.Unlock()
		if id == "" {
			Fail(w, 401, "unauthorized")
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" && !equal(s.csrf, r.Header.Get("X-CSRF-Token")) {
			Fail(w, 403, "csrf")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *auth) manage(w http.ResponseWriter, r *http.Request) {
	var v struct{ Current, Password string }
	action := r.PathValue("action")
	if action == "password" {
		if !a.allow(r, "change") {
			Fail(w, 429, "rate_limited")
			return
		}
		if !Read(w, r, &v) {
			return
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	id, _ := a.current(r)
	if id == "" {
		Fail(w, 401, "unauthorized")
		return
	}
	switch action {
	case "logout":
		delete(a.sessions, id)
		setSessionCookie(w, r, "", -1)
	case "revoke":
		s := a.sessions[id]
		clear(a.sessions)
		a.sessions[id] = s
	case "password":
		if !a.admin.Match(v.Current) {
			Fail(w, 403, "invalid_login")
			return
		}
		p, err := NewPassword(v.Password)
		if err != nil {
			Fail(w, 400, "password_length")
			return
		}
		if config.SaveWeb("admin", p) != nil {
			Fail(w, 500, "save_failed")
			return
		}
		a.admin = p
		clear(a.sessions)
		a.issue(w, r)
		return
	default:
		Fail(w, 404, "not_found")
		return
	}
	JSON(w, true)
}
