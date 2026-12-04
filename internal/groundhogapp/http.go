package groundhogapp

import (
	"context"
	"net/http"
	"time"

	"github.com/earthboundkid/mid"
	"github.com/earthboundkid/versioninfo/v2"
	"github.com/getsentry/sentry-go"
	"github.com/go-chi/chi/v5/middleware"
)

func (app *appEnv) logRoute(h http.Handler) http.Handler {
	return middleware.RequestLogger(&middleware.DefaultLogFormatter{Logger: logger})(h)
}

func (app *appEnv) logErr(ctx context.Context, err error) {
	if hub := sentry.GetHubFromContext(ctx); hub != nil {
		hub.CaptureException(err)
	} else {
		logger.Printf("sentry not in context")
	}

	logger.Printf("err: %v", err)
}

func timeoutMiddleware(timeout time.Duration) mid.Middleware {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, stop := context.WithTimeout(r.Context(), timeout)
			defer stop()
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func versionMiddleware(next http.Handler) http.Handler {
	version := versioninfo.Short()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Groundhog-Version", version)
		next.ServeHTTP(w, r)
	})
}

func (app *appEnv) replyErr(err error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		app.logErr(r.Context(), err)
		// TODO
	}
}
