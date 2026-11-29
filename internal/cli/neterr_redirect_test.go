package cli

import (
	"errors"
	"fmt"
	"net/url"
	"testing"

	"github.com/heartleo/zlib/internal/zlib"
)

// exitCode files a redirect loop under network failures, so the screens that
// describe network failures, and offer another domain, must agree.
func TestARedirectLoopIsDescribedAsANetworkProblem(t *testing.T) {
	err := &url.Error{Op: "Get", URL: "https://z-lib.example/x", Err: fmt.Errorf("%w: exceeded 10 redirects", zlib.ErrRedirectLoop)}
	if exitCode(err) != exitNetwork {
		t.Fatalf("exitCode = %d, the premise of this test is that it is a network failure", exitCode(err))
	}
	f, ok := describeNetworkError(err)
	if !ok {
		t.Fatal("describeNetworkError does not treat a redirect loop as a network problem")
	}
	if f.reason == "" || errors.Is(err, errCancelled) {
		t.Fatalf("no reason given: %+v", f)
	}
}
