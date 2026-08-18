package main

import (
	"chirpy/internal/auth"
	"chirpy/internal/database"
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
)

type UserPublic struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

type UserLoggedIn struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

type ChirpPublic struct {
	ID        uuid.UUID     `json:"id"`
	Body      string        `json:"body"`
	UserID    uuid.NullUUID `json:"user_id"`
}

// CreateUserHandler registers a user after validating and hashing the password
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
		HashedPassword: hashedPassword,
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

// updateUserHandler replaces the authenticated user email and password
func (cfg *apiConfig) updateUserHandler(w http.ResponseWriter, r *http.Request) {
	
	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		responseWithError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	userId, err := auth.ValidateJWT(tokenString, cfg.jwtSecret)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Invalid Token", http.StatusUnauthorized)
		return
	}

	type reqBody struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}
	reqData := reqBody{}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&reqData)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if reqData.Email == "" || reqData.Password == "" {
		responseWithError(w, "The new email and password are required", http.StatusBadRequest)
		return
	}

	newHashedPassword, err := auth.HashPassword(reqData.Password)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Internal error, Please try again later", http.StatusInternalServerError)
		return
	}

	params := database.UpdateUserParams{
		Email: reqData.Email,
		HashedPassword: newHashedPassword,
		ID: userId,
	}

	err = cfg.db.UpdateUser(r.Context(), params)
	if err != nil {
		sqlNoRowsCustom(w, err, "No user found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// deleteUsersHandler is limited to the dev mode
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

// loginHandler validates credentials and issues both access and refresh tokens
func (cfg *apiConfig) loginHandler(w http.ResponseWriter, r *http.Request) {

	type reqBody struct {
		Email string `json:"email"`
		Password string `json:"password"`
		/* IMPORTANT: We use a pointer *int instead of int to know whether expires_in_seconds was set to 0
		in the json body or the field was missing since its optional, if the field is missing ExpiresInSeconds will be nil not 0 
		if the user removes this field from the JSON, the decoder leaves the pointer as 'nil'. 
		// using an int, a missing field would auto initialize to 0 */
		ExpiresInSeconds *int `json:"expires_in_seconds"`
	}

	reqData := reqBody{}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&reqData)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if reqData.Email == "" || reqData.Password == "" {
		log.Println(reqData)
		responseWithError(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	if reqData.ExpiresInSeconds != nil && *reqData.ExpiresInSeconds < 1 {
		log.Println(reqData)
		responseWithError(w, "expires_in_seconds should be > 0 (optional field, default 3600)", http.StatusBadRequest)
		return
	}


	log.Println(reqData)

	user, err := cfg.db.AuthenticateUser(r.Context(), reqData.Email)
	if err != nil {
		sqlNoRowsCustom(w, err, "Incorrect email or password")
		return
	}

	isValidPassword, err := auth.CheckPasswordHash(reqData.Password, user.HashedPassword)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Internal error, Please try again later", http.StatusInternalServerError)
		return 
	}

	if !isValidPassword {		
		responseWithError(w, "Incorrect email or password", http.StatusUnauthorized)
		return
	}

	expiresIn := time.Hour
	if reqData.ExpiresInSeconds != nil && *reqData.ExpiresInSeconds > 0 {
		requestedDuration := time.Second * time.Duration(*reqData.ExpiresInSeconds)

		if requestedDuration < expiresIn {
			expiresIn = requestedDuration
		}
	}

	token, err := auth.MakeJWT(user.ID, cfg.jwtSecret, expiresIn)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Internal error, Please try again later", http.StatusInternalServerError)
		return 
	}

	refreshTokenString := auth.MakeRefreshToken()

	newRefreshToken := database.AddRefreshTokenParams{
		Token: refreshTokenString,
		UserID: user.ID,
		ExpiresAt: time.Now().UTC().Add(time.Hour * 60 * 24),
	}

	_, err = cfg.db.AddRefreshToken(r.Context(), newRefreshToken)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Internal error, Please try again later", http.StatusInternalServerError)
		return
	}

	outputUser := UserLoggedIn{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
		Token: token,
		RefreshToken: refreshTokenString,
	}


	respondWithJSON(w, http.StatusOK, outputUser)

}

// upgradeUserHandler checks the payment processor event and updates Chirpy red status
func (cfg *apiConfig) upgradeUserHandler(w http.ResponseWriter, r *http.Request) {

	token, err := auth.GetApiKey(r.Header)
	if err != nil {
		responseWithError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	if token != cfg.paymentProcessorToken {
		responseWithError(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	type reqBody struct {
		Event string `json:"event"`
		Data struct {
			UserId string `json:"user_id"`
		} `json:"data"`
	}

	reqData := reqBody{}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&reqData)
	if err != nil {
		log.Print(err)
		responseWithError(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if reqData.Event == "" || reqData.Data.UserId == "" {
		responseWithError(w, "Missing required key", http.StatusBadRequest)
		return
	}

	if reqData.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userIdParsed, err := uuid.Parse(reqData.Data.UserId)
	if err != nil {
		responseWithError(w, "Invalid user id", http.StatusBadRequest)
		return
	}

	err = cfg.db.UpgradeUser(r.Context(), userIdParsed)
	if err != nil {
		sqlNoRowsCustom(w, err, "User does not exist")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// generateAccessTokenHandler exchanges a valid refresh token for a fresh jwt token
func (cfg *apiConfig) generateAccessTokenHandler(w http.ResponseWriter, r *http.Request) {

	if r.ContentLength != 0 {
		log.Println(r.ContentLength)
		responseWithError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	type respBody struct {
		AccessToken string `json:"token"`
	}


	refreshTokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		responseWithError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	userAndToken, err := cfg.db.GetUserFromRefreshToken(r.Context(), refreshTokenString)
	if err != nil {
		sqlNoRowsCustom(w, err, "Invalid refresh token")
		return
	}

	if userAndToken.RevokedAt.Valid {
		log.Println("Invalid token: revoked at ", userAndToken.RevokedAt)
		responseWithError(w, "Invalid refresh token", http.StatusUnauthorized)
		return
	}

	if time.Now().UTC().After(userAndToken.ExpiresAt) {
		log.Println("Invalid token: expired at ", userAndToken.RevokedAt)
		responseWithError(w, "Expired refresh token", http.StatusUnauthorized)
		return
	}

	userId := userAndToken.UserID
	accesstoken, err := auth.MakeJWT(userId, cfg.jwtSecret, time.Hour)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Internal error, Please try again later", http.StatusInternalServerError)
		return
	}

	respData := respBody{
		AccessToken: accesstoken,
	}

	respondWithJSON(w, http.StatusOK, respData)
}

// revokeTokenHandler revokes a refresh token 
func (cfg *apiConfig) revokeTokenHandler(w http.ResponseWriter, r *http.Request) {

	if r.ContentLength != 0 {
		log.Println(r.ContentLength)
		responseWithError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	refreshTokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		responseWithError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	token, err := cfg.db.CheckRefreshToken(r.Context(), refreshTokenString)
	if err != nil {
		sqlNoRowsCustom(w, err, "Invalid refresh token")
		return
	}

	if token.RevokedAt.Valid || time.Now().UTC().After(token.ExpiresAt) {
		responseWithError(w, "Invalid refresh token", http.StatusUnauthorized)
		return
	}

	err = cfg.db.RevokeRefreshtoken(r.Context(), token.Token)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Internal error, Please try again later", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// CreateChirp creates a chirp for the user found in the access token
func (cfg *apiConfig) CreateChirp(w http.ResponseWriter, r *http.Request) {

	type reqBody struct {
		Body string `json:"body"`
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
		log.Println(err)
		responseWithError(w, "body key is required!", http.StatusBadRequest)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		responseWithError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	userId, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		responseWithError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	user, err := cfg.db.GetUserById(r.Context(), userId)
	if err != nil {
		sqlNoRowsCustom(w, err, "Chirp not found")
		return
	}

	nullableUserID := uuid.NullUUID{}

	if user.ID != uuid.Nil {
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

// getChirpsHandler supports optional user filtering and in memory sorting.
func (cfg *apiConfig) getChirpsHandler(w http.ResponseWriter, r *http.Request) {

	userId := r.URL.Query().Get("user_id")
	sortRequest := r.URL.Query().Get("sort")

	if sortRequest != "desc" {
		sortRequest = "asc"
	}

	var chirps []database.Chirp
	var err error

	if userId == "" {
		chirps, err = cfg.db.GetAllChirps(r.Context())
		if err != nil {
			log.Println(err)
			responseWithError(w, "Error retrieving the chirps", http.StatusInternalServerError)
			return
		}
	} else {
		userIdParsed, err := uuid.Parse(userId)
		if err != nil {
			log.Println(err)
			responseWithError(w, "Invalid user_id", http.StatusBadRequest)
			return
		}

		userIdNullable := uuid.NullUUID{
			UUID: userIdParsed,
			Valid: true,
		}

		chirps, err = cfg.db.GetChirpsByUser(r.Context(), userIdNullable)
		if err != nil {
			log.Println(err)
			responseWithError(w, "Error retrieving the chirps", http.StatusInternalServerError)
			return
		}
	}

	if sortRequest == "asc" {
		slices.SortFunc(chirps, func(a, b database.Chirp) int {
		return a.CreatedAt.Compare(b.CreatedAt)
		})
	}
	
	if sortRequest == "desc" {
		slices.SortFunc(chirps, func(a, b database.Chirp) int {
			return b.CreatedAt.Compare(a.CreatedAt)
		})
	}

	respondWithJSON(w, http.StatusOK, chirps)
}

// getChirpHandler returns a single chirp using path parameter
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
		sqlNoRowsCustom(w, err, "Chirp not found")
		return
	}

	respChirp := ChirpPublic{
		ID: chirpQueryResp.ID,
		Body: chirpQueryResp.Body,
	}

	respondWithJSON(w, http.StatusOK, respChirp)
}

// deleteChirp  
func (cfg *apiConfig) deleteChirp(w http.ResponseWriter, r *http.Request) {

	if r.ContentLength != 0 {
		responseWithError(w, "No JSON body is allowed", http.StatusBadRequest)
		return
	}

	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		responseWithError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	userId, err := auth.ValidateJWT(tokenString, cfg.jwtSecret)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	chirpId := r.PathValue("chirpId")
	chirpParsedId, err := uuid.Parse(chirpId)
	if err != nil {
		log.Println(err)
		responseWithError(w, "Internal error, Please try again later", http.StatusInternalServerError)
		return
	}

	// not really useful cuz in the deleteChirp matches the row based on the chirp id and the user id 
	actualChirpUserId, err := cfg.db.GetChirpUserId(r.Context(), chirpParsedId)
	if err != nil {
		sqlNoRowsCustom(w, err, "Chirp not found")
		return
	}
	
	if actualChirpUserId.UUID != userId {
		responseWithError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userIdNullable := uuid.NullUUID{
		UUID: userId,
		Valid: true,
	}

	params := database.DeleteChirpParams{
		ID: chirpParsedId,
		UserID: userIdNullable,
	}

	err = cfg.db.DeleteChirp(r.Context(), params)
	if err != nil {
		sqlNoRowsCustom(w, err, "Chirp not found")
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}

// A simple request to validate if the server is up
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")

	w.WriteHeader(http.StatusOK)

	w.Write([]byte("ok"))
}

// validateChirpHandler checks the length and replaces words from the profanity dictionary.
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

// test
func generateCheckUserCookie(w http.ResponseWriter, r *http.Request) {

	cookie := http.Cookie{
		Name: "refresh_token",
		Value: auth.MakeRefreshToken(),
		HttpOnly: true, // cant be read by js 
		Secure: true, // works with https only 
		MaxAge: 60 * 60, // in seconds
		Path: "/",
	}

	userCookie, err := r.Cookie("refresh_token")
	if err != nil {
		w.Write([]byte("No token found"))
		return
	}

	if userCookie.MaxAge < 1 {
		http.SetCookie(w, &cookie)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("TOKEN EXPIRED! CREATED A NEW ONE\n"))
	}

}