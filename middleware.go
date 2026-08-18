package main

import(
	"log"
	"net/http"
	"fmt"
)

// middlewareLog logs the HTTP method and path before handing the request to the next handler
func middlewareLog(next http.Handler) http.Handler {

    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("%s %s", r.Method, r.URL.Path)
        next.ServeHTTP(w, r)
    })
}

// metricsHandler outputs the number of requests of the static file handler
func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Add("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(http.StatusOK)
    fmt.Fprintf(w, "Hits: %d", cfg.fileserverHits.Load())
}

// metricsResetHandler resets the shared file server request counter
func (cfg *apiConfig) metricsResetHandler(w http.ResponseWriter,r *http.Request) {
    w.Header().Add("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(http.StatusOK)

    cfg.fileserverHits.Store(0)
    w.Write([]byte("Counter reset successfully"))
}

// middlewareMetricsInc counts requests that pass through the static file server
func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
    
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        cfg.fileserverHits.Add(1)
        next.ServeHTTP(w, r)
    })
}