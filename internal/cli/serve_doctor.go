package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/heartleo/zlib/internal/server"
	"github.com/heartleo/zlib/internal/zlib"
)

const doctorStreamType = "application/x-ndjson"

type doctorStreamResult struct {
	Index int              `json:"index"`
	Check zlib.DomainCheck `json:"check"`
}

// Redirect URLs and transport errors can contain credentials. Only a verified
// origin may be offered to the browser as a mirror.
func webDoctorCheck(check zlib.DomainCheck) zlib.DomainCheck {
	origin, _ := usableOrigin(check)
	return zlib.DomainCheck{
		Domain: check.Domain, Status: check.Status, HTTPStatus: check.HTTPStatus, FinalURL: origin,
	}
}

func (a *webApp) doctor(w http.ResponseWriter, r *http.Request) {
	p, domains := a.snapshot(), zlib.KnownDomains()
	w.Header().Add("Vary", "Accept")
	if strings.EqualFold(r.Header.Get("Accept"), doctorStreamType) {
		streamDoctor(w, r, domains, p.probeOptions())
		return
	}

	// Keep candidate order within each group for clients expecting one array.
	available := make([]zlib.DomainCheck, 0, len(domains))
	var unavailable []zlib.DomainCheck
	for _, result := range probes(r.Context(), p, domains) {
		check := webDoctorCheck(result)
		if check.FinalURL != "" {
			available = append(available, check)
		} else {
			unavailable = append(unavailable, check)
		}
	}
	server.JSON(w, append(available, unavailable...))
}

func streamDoctor(w http.ResponseWriter, r *http.Request, domains []string, opts zlib.DomainProbeOptions) {
	w.Header().Set("Content-Type", doctorStreamType)
	w.Header().Set("X-Accel-Buffering", "no")
	enc := json.NewEncoder(w)
	ctrl := http.NewResponseController(w)
	send := func(record any) bool {
		return enc.Encode(record) == nil && ctrl.Flush() == nil
	}
	if !send(map[string][]string{"domains": domains}) {
		return
	}

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	for event := range streamDomainChecksWithOptions(ctx, domains, opts) {
		if ctx.Err() != nil || !send(doctorStreamResult{Index: event.index, Check: webDoctorCheck(event.check)}) {
			return
		}
	}
}
