package zlib

import (
	"net/url"
	"testing"
)

// The jar must never replay an HTTPS session over plain HTTP, whichever order
// the session is restored in: SetCookies marks the cookies Secure, and a later
// SetDomain that re-adds them for the new host used to drop the mark.
func TestSessionCookiesStayHTTPSOnlyAfterSetDomain(t *testing.T) {
	c := NewClient(WithDomain("https://mirror.example"))
	c.SetCookies(map[string]string{"remix_userkey": "FAKE-KEY"})
	c.SetDomain("https://mirror.example")

	plain, err := url.Parse("http://mirror.example/")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.httpClient.Jar.Cookies(plain); len(got) != 0 {
		t.Fatalf("the session would be sent over plain HTTP: %v", got)
	}
	secure, _ := url.Parse("https://mirror.example/")
	if got := c.httpClient.Jar.Cookies(secure); len(got) != 1 {
		t.Fatalf("the session is not sent over HTTPS: %v", got)
	}
}

func TestSetCookiesBeforeSetDomainStillMarksThemSecure(t *testing.T) {
	c := NewClient()
	c.SetCookies(map[string]string{"remix_userkey": "FAKE-KEY"})
	c.SetDomain("https://mirror.example")

	plain, _ := url.Parse("http://mirror.example/")
	if got := c.httpClient.Jar.Cookies(plain); len(got) != 0 {
		t.Fatalf("the session would be sent over plain HTTP: %v", got)
	}
}
