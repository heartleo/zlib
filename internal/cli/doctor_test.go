package cli

import (
	"errors"
	"strings"
	"testing"

	zlib "github.com/heartleo/zlib/internal/zlib"
)

// doctor used to exit 0 with "No available EAPI domains found." (or `[]`),
// so a script could not tell an unreachable network from success.
func TestNoDomainsErrorFailsOnlyWhenNothingIsUsable(t *testing.T) {
	err := noDomainsError(nil)
	if !errors.Is(err, zlib.ErrNoDomain) || !strings.Contains(err.Error(), "--proxy") {
		t.Fatalf("noDomainsError(nil) = %v, want ErrNoDomain with a --proxy hint", err)
	}
	if err := noDomainsError([]zlib.DomainCheck{{Domain: "https://z-lib.gd"}}); err != nil {
		t.Fatalf("noDomainsError with a usable domain = %v", err)
	}
}

func TestAvailableDomains(t *testing.T) {
	results := []zlib.DomainCheck{
		{Domain: "https://z-lib.gd", Status: zlib.DomainStatusHealthy, FinalURL: "https://z-lib.gd/eapi/info/domains", ZLibEAPI: true},
		{Domain: "https://challenge.example", Status: zlib.DomainStatusChallenged},
		{Domain: "https://blocked.example", Status: zlib.DomainStatusDiamWallBlocked},
		{Domain: "https://hop.example", Status: zlib.DomainStatusHealthy, FinalURL: "https://untrusted.example/eapi/info/domains", ZLibEAPI: true},
	}
	got := availableDomains(results)
	if len(got) != 1 || got[0].Domain != "https://z-lib.gd" {
		t.Fatalf("availableDomains() = %+v", got)
	}
	if got := availableDomains(nil); got == nil || len(got) != 0 {
		t.Fatalf("availableDomains(nil) = %+v, want empty JSON array", got)
	}
}

func TestValidateDoctorProxy(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr bool
	}{
		{name: "unset", value: "", want: ""},
		{name: "HTTP", value: "http://127.0.0.1:7890", want: "http://127.0.0.1:7890"},
		{name: "SOCKS5", value: "socks5://127.0.0.1:9050", want: "socks5://127.0.0.1:9050"},
		{name: "SOCKS5 hostname", value: "socks5h://127.0.0.1:9050", want: "socks5h://127.0.0.1:9050"},
		{name: "missing scheme", value: "127.0.0.1:7890", wantErr: true},
		{name: "unsupported scheme", value: "ftp://127.0.0.1:21", wantErr: true},
		{name: "path", value: "http://127.0.0.1:7890/proxy", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateDoctorProxy(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateDoctorProxy(%q) error = %v, wantErr %v", tt.value, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("validateDoctorProxy(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

// A host can answer the domains probe with 200 and "{}" or an error envelope.
// By status alone it is healthy, but it is not Z-Library, so doctor and the
// domain pages must not recommend it.
func TestADomainThatDoesNotAnswerAsZLibraryIsNotAvailable(t *testing.T) {
	notZLibrary := zlib.DomainCheck{Domain: "https://z-lib.gd", Status: zlib.DomainStatusHealthy, FinalURL: "https://z-lib.gd/eapi/info/domains"}
	if got := availableDomains([]zlib.DomainCheck{notZLibrary}); len(got) != 0 {
		t.Errorf("doctor recommends a host that did not answer as Z-Library: %+v", got)
	}
	if origin, ok := usableOrigin(notZLibrary); ok {
		t.Errorf("the domain page offers %s, which did not answer as Z-Library", origin)
	}
	real := notZLibrary
	real.ZLibEAPI = true
	if len(availableDomains([]zlib.DomainCheck{real})) != 1 {
		t.Error("a host that answered as Z-Library was dropped")
	}
	if _, ok := usableOrigin(real); !ok {
		t.Error("the domain page dropped a host that answered as Z-Library")
	}
}
