package main

import (
	"chirpy/internal/auth"
	"chirpy/internal/database"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type UserPublic struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

type ChirpPublic struct {
	ID        uuid.UUID     `json:"id"`
	Body      string        `json:"body"`
	UserID    uuid.NullUUID `json:"user_id"`
}

func (cfg *apiConfig) CreateUserHandler(w http.ResponseWriter, r *http.Request) {

	type reqBody struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}

	reqParsed := reqBody{}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&reqParsed)
	if err != nil {
		responseWithError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if reqParsed.Email == "" || reqParsed.Password == "" {
		responseWithError(w, "the email and password keys are required", http.StatusBadRequest)
		return
	}

	hashedPassword, err := auth.HashPassword(reqParsed.Password)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Failed to create the user", http.StatusInternalServerError)
		return
	}

	newUser := database.CreateUserParams{
		ID: uuid.New(),
		Email: reqParsed.Email,
		Password: hashedPassword,
	}
	user, err := cfg.db.CreateUser(r.Context(), newUser)
	if err != nil {
		responseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	respUser := UserPublic{
		ID: user.ID,
		Email: user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
	
	respondWithJSON(w, http.StatusCreated, respUser)
}

func (cfg *apiConfig) deleteUsersHandler(w http.ResponseWriter, r *http.Request) {

	if cfg.platform != "dev" {
		responseWithError(w, "", http.StatusForbidden)
		return
	}

	err := cfg.db.DeleteAllUsers(r.Context())
	if err != nil {
		log.Println(err)
		responseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Users reset successfully!"))

}

func (cfg *apiConfig) CreateChirp(w http.ResponseWriter, r *http.Request) {

	type reqBody struct {
		Body string `json:"body"`
		UserId *uuid.UUID `json:"user_id"`
	}

	reqParsed := reqBody{}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&reqParsed)
	if err != nil {
		log.Println(err)
		responseWithError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if reqParsed.Body == "" {
		log.Println("Empty body is now allowed")
		responseWithError(w, "body key is required!", http.StatusBadRequest)
		return
	}

	nullableUserID := uuid.NullUUID{}
	if reqParsed.UserId != nil {

		user, err := cfg.db.GetUserById(r.Context(), *reqParsed.UserId)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows){
				responseWithError(w, "No user found", http.StatusBadRequest)
				return
			} 

			log.Println(err)
			responseWithError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		nullableUserID.UUID = user.ID
		nullableUserID.Valid = true
	}


	newChirp := database.CreateChirpParams{
		ID: uuid.New(),
		Body: reqParsed.Body,
		UserID: nullableUserID,
	}

	chirp, err := cfg.db.CreateChirp(r.Context(), newChirp)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Error creating the resource", http.StatusInternalServerError)
		return
	}

	respChirp := ChirpPublic{
		ID: chirp.ID,
		Body: chirp.Body,
		UserID: chirp.UserID,
	}

	respondWithJSON(w, http.StatusCreated, respChirp)

}

func (cfg *apiConfig) getChirpsHandler(w http.ResponseWriter, r *http.Request) {

	chirps, err := cfg.db.GetAllChirps(r.Context())
	if err != nil {
		log.Println(err)
		responseWithError(w, "Error retrieving the chirps", http.StatusInternalServerError)
	}

	respondWithJSON(w, http.StatusOK, chirps)
	
}

func (cfg *apiConfig) getChirpHandler(w http.ResponseWriter, r *http.Request) {

	
	reqChirpId := r.PathValue("chirpID")
	reqChirpIdParsed, err := uuid.Parse(reqChirpId)
	if err != nil {
		log.Println(err)
		responseWithError(w, "invalid uuid", http.StatusBadRequest)
		return
	}

	chirpQueryResp, err := cfg.db.GetChirp(r.Context(), reqChirpIdParsed)
	if err != nil {

		log.Println(err)
		if errors.Is(err, sql.ErrNoRows) {
			responseWithError(w, "Chirp not found", http.StatusNotFound)
			return
		}
		
		responseWithError(w, "Error retrieving the chirp", http.StatusInternalServerError)
		return
	}

	respChirp := ChirpPublic{
		ID: chirpQueryResp.ID,
		Body: chirpQueryResp.Body,
	}

	respondWithJSON(w, http.StatusOK, respChirp)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")

	w.WriteHeader(http.StatusOK)

	w.Write([]byte("ok"))
}

func validateChirpHandler(w http.ResponseWriter, r *http.Request) {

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

}

