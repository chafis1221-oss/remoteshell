package middleware

import (
    "log"
    "net/http"
    "time"
)

func Logger() func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()

            // Create custom response writer to capture status code
            lrw := &loggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

            next.ServeHTTP(lrw, r)

            // Log request
            log.Printf("[%s] %s %s %d %v",
                r.Method,
                r.URL.Path,
                r.RemoteAddr,
                lrw.statusCode,
                time.Since(start),
            )
        })
    }
}

type loggingResponseWriter struct {
    http.ResponseWriter
    statusCode int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
    lrw.statusCode = code
    lrw.ResponseWriter.WriteHeader(code)
}