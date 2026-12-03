package groundhogapp

import (
	"io/fs"
	"net/http"
	"path/filepath"
	"time"

	"github.com/earthboundkid/mid"
	"github.com/spotlightpa/groundhog/static"
)

func (app *appEnv) routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /_groundhog/healthcheck", mid.Controller(app.healthcheck))

	// Register static files
	fs.WalkDir(static.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		mux.HandleFunc("GET /"+path, func(w http.ResponseWriter, r *http.Request) {
			if app.isProd() {
				http.ServeFileFS(w, r, static.FS, path)
			} else {
				http.ServeFile(w, r, filepath.Join("static", path))
			}
		})
		return nil
	})

	mw := mid.Stack{
		app.logRoute,
		timeoutMiddleware(10 * time.Second),
	}
	return mw.Handler(mux)
}
