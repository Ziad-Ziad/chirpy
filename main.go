package main

import (
	"chirpy/internal/database"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/golang-jwt/jwt/v5"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	db *database.Queries
    fileserverHits atomic.Int32 // is a really cool standard-library type that allows us to safely increment and read an integer value across multiple goroutines (HTTP requests).
	platform string
	jwtSecret string
}


func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
    
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        cfg.fileserverHits.Add(1)
        next.ServeHTTP(w, r)
    })
}

// 1. Define your custom claims struct
type UserClaims struct {
    Name  string `json:"name"`
    Email string `json:"email"`
    jwt.RegisteredClaims // Embed the standard claims here
}


func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading the .env file: %s", err)
	}
	
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatalf("The DB url is missing")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error configuring the db connection: %s", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		fmt.Println(err.Error())
	}

	dbQueries := database.New(db)

	apiCfg := apiConfig{
		db: dbQueries,
		platform: os.Getenv("PLATFORM"),
		jwtSecret: os.Getenv("JWTSECRET"),
	}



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
    mux.HandleFunc("GET /healthz", healthHandler)

	// Decode JSON request body IMPORTANT
	mux.HandleFunc("POST /api/validate_chirp", validateChirpHandler)

	// Create user
	mux.HandleFunc("POST /api/users", apiCfg.CreateUserHandler)

	// Update user
	mux.HandleFunc("PUT /api/users", apiCfg.updateUserHandler)

	// Get refresh token
	mux.HandleFunc("POST /api/refresh", apiCfg.generateAccessTokenHandler)

	// Revoke refresh token
	mux.HandleFunc("POST /api/revoke", apiCfg.revokeTokenHandler)
    
	// Delet all users
	mux.HandleFunc("POST /admin/reset", apiCfg.deleteUsersHandler)

	// Log in user
	mux.HandleFunc("POST /api/login", apiCfg.loginHandler)

	// Create Chirp
	mux.HandleFunc("POST /api/chirps", apiCfg.CreateChirp)

	// Get all Chirps
	mux.HandleFunc("GET /api/chirps", apiCfg.getChirpsHandler)

	// Get chirp
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.getChirpHandler)

	// Delete Chirp
	mux.HandleFunc("DELETE /api/chirps/{chirpId}", apiCfg.deleteChirp)

	// Cookies test
	mux.HandleFunc("GET /api/users/{userID}/cookie", generateCheckUserCookie)


    server := &http.Server{
        Addr: ":8080",
        Handler: mux,
    }

    err = server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}



/* 
TO RUN WITH REST CLIENT FOR TESTING THE ENDPONTS


POST http://localhost:8080/api/login

{
	"email": "test@gmail.com",
	"password": "1234",
	"expires_in_seconds": 34444

}

POST http://localhost:8080/api/login

{
	"email": "ziad1@gmail.com",
	"password": "1234",
	"expires_in_seconds": 34444

}

PUT http://localhost:8080/api/users
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJyb2xlIjoidXNlciIsImlzcyI6ImNoaXJweS1hY2Nlc3MiLCJzdWIiOiJhODM5ODgzNS1lYTk4LTRjNjItYmNjNy0xNmIwZjkzY2JhOGEiLCJleHAiOjE3ODY4OTkzMDQsImlhdCI6MTc4Njg5NTcwNH0.dl-00M2AMH_bya4TGtKmSRTh6Hqg-dgezrUkkWStZjA

{
"email": "ziad1@gmail.com",
"password": "1234"
}


POST http://localhost:8080/api/chirps
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJyb2xlIjoidXNlciIsImlzcyI6ImNoaXJweS1hY2Nlc3MiLCJzdWIiOiI3YWYxOTgyMi04OThkLTRmM2ItYWIzNy05ZWU0NDgzMDMwOTIiLCJleHAiOjE3ODY5MDExNjksImlhdCI6MTc4Njg5NzU2OX0.gHjrrkOvwgP6C54bCo25eOGiF_1bH-IoZskGU3UmYqQ

{
	"body": "This is my first chirp"
}

DELETE http://localhost:8080/api/chirps/55802e4d-9315-42fe-b061-4a101bc8f5a4
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJyb2xlIjoidXNlciIsImlzcyI6ImNoaXJweS1hY2Nlc3MiLCJzdWIiOiI3YWYxOTgyMi04OThkLTRmM2ItYWIzNy05ZWU0NDgzMDMwOTIiLCJleHAiOjE3ODY5MDExNjksImlhdCI6MTc4Njg5NzU2OX0.gHjrrkOvwgP6C54bCo25eOGiF_1bH-IoZskGU3UmYqQ

{
	"body": "This is my first chirp"
}




  "email": "ziad@gmail.com",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJyb2xlIjoidXNlciIsImlzcyI6ImNoaXJweS1hY2Nlc3MiLCJzdWIiOiI3YWYxOTgyMi04OThkLTRmM2ItYWIzNy05ZWU0NDgzMDMwOTIiLCJleHAiOjE3ODY5MDExNjksImlhdCI6MTc4Njg5NzU2OX0.gHjrrkOvwgP6C54bCo25eOGiF_1bH-IoZskGU3UmYqQ",
  "refresh_token": "8662e24aef07835deff8ead8efb2849bd6a5884bf7b73c971ce3a0467d75d101"



    "email": "test@gmail.com",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJyb2xlIjoidXNlciIsImlzcyI6ImNoaXJweS1hY2Nlc3MiLCJzdWIiOiI5OTAxZTEzYS0wZTJmLTQwZDAtOGRhNi1lZmE1MmJiM2JkNzEiLCJleHAiOjE3ODY5MDExODMsImlhdCI6MTc4Njg5NzU4M30.WBjJtd1HuJ1DKce5MemDUo1f65oVby17g_laBQQ9y0w",
  "refresh_token": "0f894aa7c11ff6d785b0df2dccf7f72771192c7fad6e31b183529162258651e6"
*/