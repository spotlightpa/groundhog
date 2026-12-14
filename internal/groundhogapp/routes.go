package groundhogapp

import (
	"net/http"
	"net/url"

	"github.com/spotlightpa/groundhog/internal/bob"
	"github.com/spotlightpa/groundhog/static"
)

func (app *appEnv) healthcheck(w http.ResponseWriter, r *http.Request) http.Handler {
	return app.replyJSON("OK")
}

func (app *appEnv) getViewPreview(w http.ResponseWriter, r *http.Request) http.Handler {
	if err := r.ParseForm(); err != nil {
		return app.replyErr(err)
	}
	src := r.Form.Get("zip-source")
	if _, err := app.svc.Bob.FileServer(bob.ID(src)); err != nil {
		return app.replyHTMLErr(err)
	}
	app.sessionManager.Put(r.Context(), "zip-source", src)
	dst, _ := url.JoinPath("/", r.Form.Get("dst"))
	http.Redirect(w, r, dst, http.StatusFound)
	return nil
}

func (app *appEnv) getOther(w http.ResponseWriter, r *http.Request) http.Handler {
	src := app.sessionManager.GetString(r.Context(), "zip-source")
	if src == "" {
		return http.HandlerFunc(app.notFound)
	}
	if h, err := app.svc.Bob.FileServer(bob.ID(src)); err != nil {
		return app.replyHTMLErr(err)
	} else {
		w.Header().Set("Cache-Control", "private")
		return h
	}
}

func (app *appEnv) notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	w.Write(static.FourOhFour)
}
