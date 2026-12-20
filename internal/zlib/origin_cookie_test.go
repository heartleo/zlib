package zlib

import (
	"errors"
	"net/http"
	"testing"
)

func TestDownloadChallengeReportsOnlyOrigin(t *testing.T) {
	c, _ := newCredentialTestClient(t, func(r *http.Request) *http.Response {
		return fakeResponse(r, http.StatusOK, http.Header{"Content-Type": {"text/html"}}, "<title>DiamWall</title>")
	})
	_, err := c.OpenDownload(t.Context(), "https://user@files.example:8443/fixture/book.epub?key=fixture")
	var challenge *BotProtectionError
	if !errors.As(err, &challenge) || challenge.URL != "https://files.example:8443" {
		t.Error("expected a challenge error identifying only the download origin")
	}
}

func TestDownloadJarOnlyUsesConfiguredOrigin(t *testing.T) {
	const (
		mirror = "https://mirror.example"
		start  = mirror + "/start"
		port   = mirror + ":8443/file"
		cdn    = "https://cdn.mirror.example/file"
		end    = mirror + "/end"
	)
	c, rec := newCredentialTestClient(t, func(r *http.Request) *http.Response {
		switch r.URL.String() {
		case start:
			resp := redirectResponse(r, port)
			resp.Header.Add("Set-Cookie", "clearance=fixture; Domain=mirror.example; Path=/")
			return resp
		case port, cdn:
			if r.Header.Get("Cookie") != "" {
				t.Errorf("sent cookies to %s", r.URL.Host)
			}
			next := cdn
			if r.URL.String() == cdn {
				next = end
			}
			resp := redirectResponse(r, next)
			resp.Header.Add("Set-Cookie", "injected=fixture; Domain=mirror.example; Path=/")
			return resp
		case end:
			if _, err := r.Cookie("injected"); err == nil {
				t.Error("a foreign response changed the mirror's jar")
			}
			if _, err := r.Cookie("clearance"); err != nil {
				t.Error("the mirror's own cookie was lost")
			}
		}
		return fileResponse(r)
	})
	c.SetDomain(mirror)
	old := "https://" + credMirror + "/file"
	for _, link := range []string{old, start} {
		stream, err := c.OpenDownload(t.Context(), link)
		if err != nil {
			t.Fatal(err)
		}
		stream.Body.Close()
	}
	assertCredentials(t, rec, old, false)
	assertCredentials(t, rec, start, true)
	assertCredentials(t, rec, port, false)
	assertCredentials(t, rec, cdn, false)
	assertCredentials(t, rec, end, true)
}

func TestEAPIRedirectOnlySendsCredentialsToConfiguredOrigin(t *testing.T) {
	useUserMirrors(t, "mirror.example")
	const (
		start = "https://" + credMirror + "/profile"
		other = "https://mirror.example/profile"
		sub   = "https://files." + credMirror + "/profile"
		port  = "https://" + credMirror + ":8443/profile"
	)
	c, rec := newCredentialTestClient(t, func(r *http.Request) *http.Response {
		switch r.URL.String() {
		case start:
			return redirectResponse(r, other)
		case other:
			return redirectResponse(r, sub)
		case sub:
			return redirectResponse(r, port)
		}
		return fakeResponse(r, http.StatusOK, nil, `{"success":1}`)
	})
	c.Logout()
	c.SetCookies(map[string]string{"remix_userid": "fake-user", "remix_userkey": "FAKE-KEY"})
	if _, err := c.eapiGet("/profile", nil); err != nil {
		t.Fatal(err)
	}
	assertCredentials(t, rec, start, true)
	assertCredentials(t, rec, other, false)
	assertCredentials(t, rec, sub, false)
	assertCredentials(t, rec, port, false)
}

func TestLoginRedirectOnlyFollowsConfiguredOrigin(t *testing.T) {
	useUserMirrors(t, "mirror.example")
	const start = "https://" + credMirror + eapiLoginPath
	for _, tc := range []struct {
		name   string
		status int
		target string
		allow  bool
	}{
		{"same mirror", http.StatusTemporaryRedirect, "https://" + credMirror + "/login", true},
		{"another mirror", http.StatusTemporaryRedirect, "https://mirror.example/login", false},
		{"different port", http.StatusPermanentRedirect, "https://" + credMirror + ":8443/login", false},
		{"converted to GET", http.StatusFound, "https://mirror.example/login", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, rec := newCredentialTestClient(t, func(r *http.Request) *http.Response {
				if r.URL.String() == start {
					return fakeResponse(r, tc.status, http.Header{"Location": {tc.target}}, "")
				}
				if r.Method != http.MethodPost || r.FormValue("password") != "fixture" {
					t.Error("login form was lost")
				}
				return fakeResponse(r, http.StatusOK, nil, `{"success":1,"user":{"id":1,"remix_userkey":"FAKE-KEY"}}`)
			})
			err := c.Login("user@example.com", "fixture")
			assertCredentials(t, rec, start, true)
			if tc.allow {
				if err != nil {
					t.Fatal(err)
				}
				assertCredentials(t, rec, tc.target, true)
			} else if !errors.Is(err, ErrLoginFailed) || len(rec.requests(tc.target)) != 0 {
				t.Error("login followed a cross-origin redirect")
			}
		})
	}
}
