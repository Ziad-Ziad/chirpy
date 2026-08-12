package main

import (
	"log"
	"net/http"
)


func main() {

	mux := http.NewServeMux()

	// A fileserver is a kind of simple web server that serves static files from the host machine.
	appHandler := http.StripPrefix("/app/", http.FileServer(http.Dir(".")))
	mux.Handle("/app/", middlewareLog(appHandler))


	// mux.Handle("/assets/logo", http.FileServer(http.Dir("/assets")))

/* 	// Serving a file 
	mux.HandleFunc("/images", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, "logo.png")
	}) */


	mux.HandleFunc("/healthz", func(w http.ResponseWriter, req *http.Request) {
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
