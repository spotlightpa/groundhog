package groundhogapp

import (
	"net/http"
	"net/url"
	"os"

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

	if err := app.readSignedGOB(r, &req); err != nil {
		return app.replyJSONErr(err)
	}
	if req.Command != "CreatePreview" {
		return app.replyJSONErr(resperr.E{M: "Invalid command"})
	}
	id := app.svc.Bob.NewBuild(req.Path, req.Data)
	return app.replyJSON(id)
}

func (app *appEnv) queryPreviewStatus(w http.ResponseWriter, r *http.Request) http.Handler {
	var req struct {
		Command string
		ID      bob.ID
	}
	if err := app.readSignedGOB(r, &req); err != nil {
		return app.replyJSONErr(err)
	}
	if req.Command != "PreviewStatus" {
		return app.replyJSONErr(resperr.E{M: "Invalid command"})
	}
	logger.Printf("getting status for %q", req.ID)
	status := app.svc.Bob.Status(req.ID)
	var err string
	if status.Error != nil {
		err = status.Error.Error()
		logger.Print(status.Log)
		app.logErr(r.Context(), status.Error)
	}
	return app.replyJSON(struct {
		Done  bool   `json:"done"`
		Error string `json:"error"`
		Log   string `json:"log"`
	}{status.Done, err, status.Log})
}

func (app *appEnv) getViewPreview(w http.ResponseWriter, r *http.Request) http.Handler {
	if err := r.ParseForm(); err != nil {
		return app.replyJSONErr(err)
	}
	id := r.Form.Get("id")
	if _, err := app.svc.Bob.FileServer(bob.ID(id)); os.IsNotExist(err) {
		return http.HandlerFunc(app.notFound)
	} else if err != nil {
		return app.replyHTMLErr(err)
	}
	app.sessionManager.Put(r.Context(), "preview-id", id)
	dst, _ := url.JoinPath("/", r.Form.Get("redirect"))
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
