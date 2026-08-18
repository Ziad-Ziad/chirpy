package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
)

// O(1) searching time complexity. The value is an empty struct which needs 0 memory allocation.
func proprofaneDictFunc() map[string]struct{} {

	return map[string]struct{}{
		"kerfuffle": {},
		"sharbert": {},
		"fornax": {},
	}
}

// replaceProfane replaces profance words in the proprofaneDictFunc with ****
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

// responseWithError applies DRY since the same code is widely used in handlers.go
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

// respondWithJSON serializes the payload and writes the response headers and status code. 
// Applies DRY since the same code is widely used in handlers.go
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

// sqlNoRowsCustom maps missing database rows to 404 HTTP response code 
// Uses sql.ErrNoRows instead of a plain text so in case the engine will change the err message string in future updates
// Applies DRY since the same code is widely used in handlers.go
func sqlNoRowsCustom(w http.ResponseWriter, err error, errorMessage string) {
	log.Println(err)
	if errors.Is(err, sql.ErrNoRows) {
		responseWithError(w, errorMessage, http.StatusNotFound)
		return
	}
	
	responseWithError(w, "Internal error, Please try again later", http.StatusInternalServerError)
}