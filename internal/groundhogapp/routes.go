package groundhogapp

import (
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/earthboundkid/resperr/v2"
	"github.com/spotlightpa/groundhog/internal/bob"
	"github.com/spotlightpa/groundhog/static"
)

func (app *appEnv) healthcheck(w http.ResponseWriter, r *http.Request) http.Handler {
	return app.replyJSON("OK")
}

func (app *appEnv) postCreatePreview(w http.ResponseWriter, r *http.Request) http.Handler {
	var req struct {
		Command, Path, Data string
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return app.replyJSONErr(err)
	}
	msg, err := app.svc.Signer.Verify(time.Now(), string(body))
	if err != nil {
		return app.replyJSONErr(resperr.E{S: http.StatusUnauthorized, E: err})
	}
	if err := msg.Decode(&req); err != nil {
		return app.replyJSONErr(resperr.E{S: http.StatusBadRequest, E: err})
	}
	if req.Command != "CreatePreview" {
		return app.replyJSONErr(resperr.E{M: "Invalid command"})
	}
	id := app.svc.Bob.NewBuild(req.Path, req.Data)
	return app.replyJSON(id)
}

func (app *appEnv) getPreviewStatus(w http.ResponseWriter, r *http.Request) http.Handler {
	if err := r.ParseForm(); err != nil {
		return app.replyJSONErr(err)
	}
	id := r.Form.Get("id")
	status := app.svc.Bob.Status(bob.ID(id))
	var err string
	if status.Error != nil {
		err = status.Error.Error()
		app.logErr(r.Context(), status.Error)
	}
	return app.replyJSON(struct {
		Done  bool   `json:"done"`
		Error string `json:"error"`
	}{status.Done, err})
}

func (app *appEnv) getViewPreview(w http.ResponseWriter, r *http.Request) http.Handler {
	if err := r.ParseForm(); err != nil {
		return app.replyJSONErr(err)
	}
	id := r.Form.Get("id")
	if _, err := app.svc.Bob.FileServer(bob.ID(id)); err != nil {
		return app.replyHTMLErr(err)
	}
	app.sessionManager.Put(r.Context(), "preview-id", id)
	dst, _ := url.JoinPath("/", r.Form.Get("dst"))
	http.Redirect(w, r, dst, http.StatusFound)
	return nil
}

func (app *appEnv) getOther(w http.ResponseWriter, r *http.Request) http.Handler {
	src := app.sessionManager.GetString(r.Context(), "preview-id")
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
