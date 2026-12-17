package groundhogapp_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/earthboundkid/assert"
	"github.com/earthboundkid/hmacsig"
	"github.com/earthboundkid/xhtml"
	"github.com/gophertools/requests/v2"
	"github.com/gophertools/requests/v2/reqhtml"
	"github.com/gophertools/requests/v2/reqtest"
	"github.com/spotlightpa/groundhog/internal/bob"
	"github.com/spotlightpa/groundhog/internal/groundhogapp"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func TestRouter(t *testing.T) {
	b := &bob.Builder{
		GitURL:    "https://github.com/spotlightpa/poor-richard.git",
		RepoPath:  os.Getenv("REPO_PATH"),
		BuildPath: filepath.Join(t.ArtifactDir(), "build"),
	}
	if b.RepoPath == "" {
		tmp := filepath.Join(t.ArtifactDir(), "repo")
		b.RepoPath = filepath.Join(tmp, "poor-richard")
		if b, err := b.CloneAndInstall(t.Context()); err != nil {
			t.Fatalf("Failed cloning: %s", b)
		}
	}
	manager := bob.New(t.Context(), b)
	signer := hmacsig.NewSigner("abc123")

	srv := httptest.NewTestServer(t, groundhogapp.NewHandler(&groundhogapp.Services{
		Signer: signer,
		Bob:    manager,
	}))
	baseURL := assert.FailsNow(t).OK(url.Parse(srv.URL))
	rb := requests.New(reqtest.Server(srv))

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
			Match(m.Get("Content-Type"), "icon")
	}).Run("fails unsigned postCreatePreview", func(be assert.TB) {
		be.NilError(rb.
			Clone().
			Path("/_groundhog/create-preview").
			Post().
			CheckStatus(http.StatusUnauthorized).
			Fetch(be.Context()))
	}).Run("signed but bad postCreatePreview", func(be assert.TB) {
		be.NilError(rb.
			Clone().
			Path("/_groundhog/create-preview").
			BodyBytes([]byte(signer.Sign(hmacsig.NewMessage(time.Now())))).
			CheckStatus(http.StatusBadRequest).
			Fetch(be.Context()))
	}).Run("end to end test", func(be assert.TB) {
		// Create a preview page
		var req = struct {
			Command, Path, Data string
		}{"CreatePreview", "content/news/2026-01-01-blah.md", `+++
title = "blah"
+++

content goes here
`}
		var rsp struct {
			Data string `json:"data"`
		}
		msg := hmacsig.NewMessage(time.Now())
		be.NilError(msg.Encode(&req))
		be.
			NilError(rb.
				Clone().
				Path("/_groundhog/create-preview").
				BodyBytes([]byte(signer.Sign(msg))).
				ToJSON(&rsp).
				Fetch(be.Context())).
			Truthy(rsp.Data)
		id := rsp.Data
		// Ping status until it builds
		start := time.Now()
		for {
			var req = struct {
				Command string
				ID      string
			}{"PreviewStatus", id}
			msg := hmacsig.NewMessage(time.Now())
			be.NilError(msg.Encode(&req))
			var rsp struct {
				Data struct {
					Done  bool   `json:"done"`
					Error string `json:"error"`
				} `json:"data"`
			}
			be.
				NilError(rb.
					Clone().
					Method("QUERY").
					Path("/_groundhog/preview-status").
					BodyBytes([]byte(signer.Sign(msg))).
					ToJSON(&rsp).
					Fetch(be.Context())).
				Falsey(rsp.Data.Error).
				True(time.Since(start) < 30*time.Second)
			if rsp.Data.Done {
				break
			} else {
				time.Sleep(500 * time.Millisecond)
			}
		}
		// Get redirected by view-preview
		cl := *srv.Client()
		cl.CheckRedirect = requests.NoFollow
		cl.Jar = requests.NewCookieJar()
		m := make(http.Header)
		be.NilError(rb.Clone().
			Client(&cl).
			Path("/_groundhog/view-preview").
			Param("id", id).
			Param("redirect", "/news/2026/01/blah/").
			ToHeaders(m).
			CheckStatus(http.StatusFound).
			Fetch(be.Context())).
			Equal(m.Get("Location"), "/news/2026/01/blah/")
		// Actual preview should load
		var doc html.Node
		be.NilError(rb.Clone().
			Client(&cl).
			Path("/news/2026/01/blah/").
			Handle(reqhtml.To(&doc)).
			Fetch(be.Context()))
		// Preview has working CSS
		link := xhtml.Select(&doc, xhtml.WithAtom(atom.Link).
			And(xhtml.WithAttr("rel", "stylesheet")).
			And(xhtml.WithAttrKey("href")))
		href := xhtml.Attr(link, "href")
		be.Truthy(link).Truthy(href)
		cssURL := be.OK(baseURL.Parse(href))
		be.NilError(rb.Clone().
			Client(&cl).
			Path(cssURL.Path).
			Fetch(be.Context()))
		// 404 if you don't use the cookie
		be.NilError(rb.Clone().
			CheckStatus(http.StatusNotFound).
			Path("/news/2026/01/blah/").
			Fetch(be.Context()))
	}).Run("bad end to end test", func(be assert.TB) {
		// Create a preview page
		var req = struct {
			Command, Path, Data string
		}{"CreatePreview", "content/news/2026-01-01-blah.md", `+++malformed file+++`}
		var rsp struct {
			Data string `json:"data"`
		}
		msg := hmacsig.NewMessage(time.Now())
		be.NilError(msg.Encode(&req))
		be.
			NilError(rb.
				Clone().
				Path("/_groundhog/create-preview").
				BodyBytes([]byte(signer.Sign(msg))).
				ToJSON(&rsp).
				Fetch(be.Context())).
			Truthy(rsp.Data)
		id := rsp.Data
		// Ping status until it builds
		start := time.Now()
		for {
			var req = struct {
				Command string
				ID      string
			}{"PreviewStatus", id}
			msg := hmacsig.NewMessage(time.Now())
			be.NilError(msg.Encode(&req))
			var rsp struct {
				Data struct {
					Done  bool   `json:"done"`
					Error string `json:"error"`
				} `json:"data"`
			}
			be.
				NilError(rb.
					Clone().
					Method("QUERY").
					Path("/_groundhog/preview-status").
					BodyBytes([]byte(signer.Sign(msg))).
					ToJSON(&rsp).
					Fetch(be.Context())).
				True(time.Since(start) < 30*time.Second)
			if rsp.Data.Done {
				be.Truthy(rsp.Data.Error)
				break
			} else {
				time.Sleep(500 * time.Millisecond)
			}
		}
	})
}
