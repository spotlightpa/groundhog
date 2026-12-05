package groundhogapp_test

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/earthboundkid/assert"
	"github.com/earthboundkid/hmacsig"
	"github.com/gophertools/requests/v2"
	"github.com/gophertools/requests/v2/reqtest"
	"github.com/spotlightpa/groundhog/internal/groundhogapp"
	"github.com/spotlightpa/groundhog/internal/sfcache"
)

// newTestServer starts an httptest.Server backed by svc.
// It registers cleanup and returns a *requests.Builder
// pre-configured with the server's base URL.
func newTestServer(t *testing.T, svc *groundhogapp.Services) *requests.Builder {
	t.Helper()
	return requests.
		New(reqtest.Server(httptest.NewTestServer(t, groundhogapp.NewHandler(svc))))
}

func TestRouter(t *testing.T) {
	rb := newTestServer(t, &groundhogapp.Services{
		Signer:  hmacsig.NewSigner("abc123"),
		FSCache: sfcache.New[fs.FS](10, nil),
	})
	assert.Run(t, "has 404 page", func(be assert.TB) {
		m := make(http.Header)
		be.NilError(rb.
			Clone().
			Path("/404").
			CheckStatus(404).
			ToHeaders(m).
			Fetch(be.Context())).
			Truthy(m.Get("Groundhog-Version")).
			Equal(m.Get("Content-Type"), "text/html; charset=utf-8")
	}).Run("has favicon", func(be assert.TB) {
		m := make(http.Header)
		be.NilError(rb.
			Clone().
			Path("/favicon.ico").
			ToHeaders(m).
			Fetch(be.Context())).
			Equal(m.Get("Content-Type"), "image/x-icon")
	})
}
