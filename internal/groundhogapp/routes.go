package groundhogapp

import (
	"io"
	"net/http"

	"github.com/spotlightpa/groundhog/static"
)

func (app *appEnv) healthcheck(w http.ResponseWriter, r *http.Request) http.Handler {
	w.WriteHeader(http.StatusOK)
	io.WriteString(w, "OK")
	return nil
}

func (app *appEnv) notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	w.Write(static.FourOhFour)
}
