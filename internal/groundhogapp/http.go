package groundhogapp

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"mime"
	"net/http"
	"time"

	"github.com/earthboundkid/mid"
	"github.com/earthboundkid/resperr/v2"
	"github.com/earthboundkid/versioninfo/v2"
	"github.com/getsentry/sentry-go"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/spotlightpa/groundhog/layouts"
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

type JSONResponse struct {
	StatusCode int                 `json:"statuscode"`
	Status     string              `json:"status"`
	Data       any                 `json:"data,omitzero"`
	Error      string              `json:"error,omitzero"`
	Details    map[string][]string `json:"details,omitzero"`
}

func (app *appEnv) writeJSON(w http.ResponseWriter, r *http.Request, obj JSONResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(obj.StatusCode)
	obj.Status = http.StatusText(obj.StatusCode)
	var opts []jsonv2.Options
	if !app.isProd() {
		opts = []jsonv2.Options{
			jsontext.WithIndent("  "),
			jsonv2.Deterministic(true),
		}
	}
	if err := jsonv2.MarshalWrite(w, obj, opts...); err != nil {
		app.logErr(r.Context(), err)
	}
}

func (app *appEnv) replyJSON(data any) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.writeJSON(w, r, JSONResponse{
			Data:       data,
			StatusCode: http.StatusOK,
		})
	})
}

func (app *appEnv) replyJSONErr(err error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.logErr(r.Context(), err)
		app.writeJSON(w, r, JSONResponse{
			StatusCode: resperr.StatusCode(err),
			Error:      resperr.UserMessage(err),
			Details:    resperr.ValidationErrors(err),
		})
	})
}

func (app *appEnv) writeHTML(w http.ResponseWriter, r *http.Request, code int, body []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	if _, err := w.Write(body); err != nil {
		app.logErr(r.Context(), err)
	}
}

func (app *appEnv) replyHTML(t func(wr io.Writer, data any) error, data any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		if err := t(&buf, data); err != nil {
			app.logErr(r.Context(), err)
			app.replyHTMLErr(err).ServeHTTP(w, r)
			return
		}
		app.writeHTML(w, r, http.StatusOK, buf.Bytes())
	}
}

func (app *appEnv) replyHTMLErr(err error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		app.logErr(r.Context(), err)
		code := resperr.StatusCode(err)
		var buf bytes.Buffer
		if err := layouts.Error(&buf, struct {
			Title      string
			Status     string
			StatusCode int
			Message    string
		}{
			Title:      fmt.Sprintf("Error %d: %s", code, http.StatusText(code)),
			Status:     http.StatusText(code),
			StatusCode: code,
			Message:    resperr.UserMessage(err),
		}); err != nil {
			app.logErr(r.Context(), err)
			return
		}
		app.writeHTML(w, r, code, buf.Bytes())
	}
}

func (app *appEnv) readJSON(r *http.Request, dst any) error {
	if ct := r.Header.Get("Content-Type"); ct != "" {
		value, _, _ := mime.ParseMediaType(ct)
		if value != "application/json" {
			return resperr.New(http.StatusUnsupportedMediaType,
				"request Content-Type must be application/json; got %s",
				ct)
		}
	}

	return jsonv2.UnmarshalRead(r.Body, dst)
}

func (app *appEnv) readSignedGOB(r *http.Request, obj any) error {
	if !app.isProd() {
		return app.readJSON(r, obj)
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	msg, err := app.svc.Signer.Verify(time.Now(), string(body))
	if err != nil {
		return resperr.E{S: http.StatusUnauthorized, E: err}
	}
	if err := msg.Decode(obj); err != nil {
		return resperr.E{S: http.StatusBadRequest, E: err}
	}
	return nil
}
