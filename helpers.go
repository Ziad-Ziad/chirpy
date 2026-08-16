package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
)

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

func sqlNoRowsCustom(w http.ResponseWriter, err error, errorMessage string) {
	log.Println(err)
	if errors.Is(err, sql.ErrNoRows) {
		responseWithError(w, errorMessage, http.StatusNotFound)
		return
	}
	
	responseWithError(w, "Internal error, Please try again later", http.StatusInternalServerError)
}