package web

import (
    "embed"
    "io/fs"
    "net/http"
    "strings"
)

//go:embed all:dist
var staticFiles embed.FS

// StaticFiles returns a http.Handler that serves the embedded static files
func StaticFiles() http.Handler {
    // Get the embedded filesystem
    subFS, err := fs.Sub(staticFiles, "dist")
    if err != nil {
        // Fallback: if dist doesn't exist, return a handler that serves nothing
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            http.NotFound(w, r)
        })
    }

    // Create file server
    fileServer := http.FileServer(http.FS(subFS))

    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Handle SPA routing: if path doesn't have extension, serve index.html
        path := r.URL.Path
        if !strings.Contains(path, ".") && path != "/" {
            // Try to serve the file, if not found serve index.html
            f, err := subFS.Open(strings.TrimPrefix(path, "/"))
            if err != nil {
                // File not found, serve index.html
                r.URL.Path = "/"
                fileServer.ServeHTTP(w, r)
                return
            }
            f.Close()
        }

        fileServer.ServeHTTP(w, r)
    })
}