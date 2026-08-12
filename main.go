package main

import (
    "fmt"
    "log"
    "net/http"
    "sync/atomic"
)

type apiConfig struct {
    fileserverHits atomic.Int32 // is a really cool standard-library type that allows us to safely increment and read an integer value across multiple goroutines (HTTP requests).
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
    
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        cfg.fileserverHits.Add(1)
        next.ServeHTTP(w, r)
    })
}

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Add("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(http.StatusOK)
    fmt.Fprintf(w, "Hits: %d", cfg.fileserverHits.Load())
}

func (cfg *apiConfig) metricsResetHandler(w http.ResponseWriter,r *http.Request) {
    w.Header().Add("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(http.StatusOK)

    cfg.fileserverHits.Store(0)
    w.Write([]byte("Counter reset successfully"))
}

func main() {

    apiCfg := apiConfig{}

    mux := http.NewServeMux()

    // A fileserver is a kind of simple web server that serves static files from the host machine.
    appHandler := http.StripPrefix("/app/", http.FileServer(http.Dir(".")))
    mux.Handle("/app/", apiCfg.middlewareMetricsInc(appHandler))


	// This endpoint will strictly ONLY accept GET requests.
    mux.HandleFunc("GET /metrics", apiCfg.metricsHandler)

	// This endpoint will strictly ONLY accept POST requests.
    mux.HandleFunc("POST /reset", apiCfg.metricsResetHandler)

    // mux.Handle("/assets/logo", http.FileServer(http.Dir("/assets")))

/*  // Serving a file 
    mux.HandleFunc("/images", func(w http.ResponseWriter, req *http.Request) {
        http.ServeFile(w, req, "logo.png")
    }) */

	// This endpoint will strictly ONLY accept GET requests.
    mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, req *http.Request) {
        w.Header().Add("Content-Type", "text/plain; charset=utf-8")

        w.WriteHeader(http.StatusOK)

        w.Write([]byte("ok"))
        
    })

    

    server := &http.Server{
        Addr: ":8080",
        Handler: mux,
    }

    server.ListenAndServe()

}

func middlewareLog(next http.Handler) http.Handler {

    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("%s %s", r.Method, r.URL.Path)
        next.ServeHTTP(w, r)
    })
}

