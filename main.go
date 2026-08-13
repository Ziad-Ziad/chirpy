package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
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
    mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Add("Content-Type", "text/plain; charset=utf-8")

        w.WriteHeader(http.StatusOK)

        w.Write([]byte("ok"))
    })

	// Decode JSON request body IMPORTANT
	mux.HandleFunc("POST /api/validate_chirp", func(w http.ResponseWriter, r *http.Request) {

		type reqParam struct {
			Body string `json:"body"`
		}
		reqData := &reqParam{}

		err := json.NewDecoder(r.Body).Decode(&reqData)
		if err != nil {
			responseWithError(w, "Error parsing the request data", http.StatusBadRequest)
			return
		}

		if len(reqData.Body) > 140 {
			responseWithError(w, "Chirp is too long", http.StatusBadRequest)
			return
		}

		respBody := replaceProfane(reqData.Body)

		succussResponse := map[string]string {
			"valid": respBody,
		}
		respondWithJSON(w, http.StatusOK, succussResponse)

	})


	// Encode JSON Response Body
	mux.HandleFunc("GET /test", func(w http.ResponseWriter, r *http.Request) {
		type returnVals struct {
			CreatedAt time.Time `json:"created_at"`
			ID int `json:"id"`
		}

		respData := returnVals{
			CreatedAt: time.Now().UTC(),
			ID: 214,
		}


		err := json.NewEncoder(w).Encode(&respData)
		if err != nil {
			log.Printf("Error parsing the data: %s", err)
			return
		}

		// data, err := json.Marshal(&respData)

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


func responseWithError(w http.ResponseWriter, msg string, errorCode int) {

	if errorCode > 499 {
		log.Printf("Internal server error 5XX %s", msg)
	}

	type errorResponse struct {
		Error string `json:"error"`
	}

	respondWithJSON(w, errorCode, errorResponse{
		Error: msg,
	})

	// respondWithJSON(w, errorCode, map[string]string{
	// 	"error": msg,
	// })
}

func respondWithJSON(w http.ResponseWriter, code int, payload any) {

	dat, err := json.Marshal(&payload)
	if err != nil {
		log.Printf("Error parsig the data: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	w.Write(dat)
}


// Zero value memory allocation for the map's values using empty struct ; Searching with O
func proprofaneDictFunc() map[string]struct{} {

	return map[string]struct{}{
		"kerfuffle": {},
		"sharbert": {},
		"fornax": {},
	}
}

func replaceProfane(text string) string {

	profaneDict := proprofaneDictFunc()

	textSlice := strings.Split(text, " ")

	for i, word := range textSlice {
		if _, ok := profaneDict[strings.ToLower(word)]; ok {
			textSlice[i] = "****"
		}
	}

	outputText := strings.Join(textSlice, " ")
	return outputText
}

/* 
TO RUN WITH REST CLIENT FOR TESTING THE ENDPONTS

POST http://localhost:8080/api/validate_chirp

{
	"body": "P://localhost: Kerfuffle d F"
}
	

*/