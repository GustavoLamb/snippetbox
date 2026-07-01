package main

import (
	"fmt"
	"net/http"

	"github.com/GustavoLamb/snippetbox/internal/tracing"
	"github.com/justinas/nosurf"
)

func (app application) tracingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		traceparent := r.Header.Get("traceparent")
		tc := tracing.ParseTraceparent(traceparent)

		if tc.TraceId == "" {
			tc, err = tracing.NewTraceContext()
			if err != nil {
				app.serverError(w, r, err)
				return
			}

			tc.Sampled = true
		} else {
			spanId, err := tracing.GenerateSpanId()
			if err != nil {
				app.serverError(w, r, err)
				return
			}
			tc.SpanId = spanId
		}

		ctx := tracing.WithTraceContext(r.Context(), tc)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func commonHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' fonts.googleapis.com; font-src fonts.gstatic.com")
		w.Header().Set("Referrer-Policy", "origin-when-cross-origin")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "deny")
		w.Header().Set("X-XSS-Protection", "0")

		w.Header().Set("Server", "Go")

		next.ServeHTTP(w, r)
	})
}

func (app *application) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var (
			ip     = r.RemoteAddr
			proto  = r.Proto
			method = r.Method
			uri    = r.URL.RequestURI()
		)

		app.log.InfoContext(r.Context(), "Recived request", "ip", ip, "proto", proto, "method", method, "uri", uri)

		next.ServeHTTP(w, r)
	})
}

func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			pv := recover()

			if pv != nil {

				w.Header().Set("Connection", "close")

				app.serverError(w, r, fmt.Errorf("%v", pv))
			}

		}()

		next.ServeHTTP(w, r)
	})

}

func (app *application) requireAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !app.isAuthenticated(r) {
			http.Redirect(w, r, "/user/login", http.StatusSeeOther)
			return
		}

		w.Header().Add("Cache-Control", "no-store")

		next.ServeHTTP(w, r)
	})
}

func (app *application) preventCSRF(next http.Handler) http.Handler {
	csrfHandler := nosurf.New(next)
	csrfHandler.SetBaseCookie(http.Cookie{
		HttpOnly: true,
		Path:     "/",
		Secure:   true,
	})

	return csrfHandler
}
