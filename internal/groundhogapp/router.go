package groundhogapp

import (
	"io/fs"
	"net/http"
	"os"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/earthboundkid/mid"
	"github.com/spotlightpa/groundhog/static"
)

// NewTestHandler builds an http.Handler for use in tests.
func NewTestHandler(svc *Services) http.Handler {
	app := &appEnv{svc: svc, env: "test"}
	return app.routes()
}

func (app *appEnv) routes() http.Handler {
	app.sessionManager = scs.New()
	app.sessionManager.Cookie.Secure = app.isProd()

	mux := http.NewServeMux()
	mw := mid.Stack{
		app.logRoute,
		timeoutMiddleware(10 * time.Second),
		app.sessionManager.LoadAndSave,
		versionMiddleware,
	}
	mw.
		Control(mux, "GET /", app.getOther).
		Control(mux, "GET /_groundhog/healthcheck", app.healthcheck).
		Control(mux, "POST /_groundhog/create-preview", app.postCreatePreview).
		Control(mux, "QUERY /_groundhog/preview-status", app.queryPreviewStatus).
		Control(mux, "GET /_groundhog/view-preview", app.getViewPreview)

		// todo: redirect feeds/most-popular-items.json

	// Register static files
	var fsys fs.FS = static.FS
	if app.isDev() {
		root, err := os.OpenRoot(app.staticPath)
		if err != nil {
			panic(err)
		}
		fsys = root.FS()
	}
	fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		mw.HandleFunc(mux, "GET /"+path, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, fsys, path)
		})
		return nil
	})

	return mux
}
