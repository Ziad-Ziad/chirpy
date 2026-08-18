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

// apiConfig holds dependencies and configuration shared by the HTTP handlers.
type apiConfig struct {
	db *database.Queries
    fileserverHits atomic.Int32 // is a really cool standard-library type that allows us to safely increment and read an integer value across multiple goroutines (HTTP requests).
	platform string
	jwtSecret string
	paymentProcessorToken string
}

type UserClaims struct {
    Name  string `json:"name"`
    Email string `json:"email"`
    jwt.RegisteredClaims
}


func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading the .env file: %s", err)
	}
	
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatalf("The DB url is missing")
	}

	// configures the database handle, does not open the actual TCP connection but creates the connection pool and other fields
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
		paymentProcessorToken: os.Getenv("PAYMENTPROCESSORKEY"),
	}



    mux := http.NewServeMux()


    // A fileserver is a kind of simple web server that serves static files from the host machine
    appHandler := http.StripPrefix("/app/", http.FileServer(http.Dir(".")))
    mux.Handle("/app/", apiCfg.middlewareMetricsInc(appHandler))


    mux.HandleFunc("GET /metrics", apiCfg.metricsHandler)

    mux.HandleFunc("POST /reset", apiCfg.metricsResetHandler)

    // mux.Handle("/assets/logo", http.FileServer(http.Dir("/assets")))

/*  // Serving a file 
    mux.HandleFunc("/images", func(w http.ResponseWriter, req *http.Request) {
        http.ServeFile(w, req, "logo.png")
    }) */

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

	// Upgrade user
	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.upgradeUserHandler)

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

	// Home
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {

		w.WriteHeader(200)
		w.Write([]byte("WELCOME IN!"))

	})

	// non existing endpoint
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// !!!! To preserve the original HTTP request method (like POST or PUT) and request body/headers when redirecting, use 307 Temporary Redirect or 308 Permanent Redirect. 
		http.Redirect(w, r, "/not-found", http.StatusTemporaryRedirect)
	})

	// not found 
	mux.HandleFunc("/not-found", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("404 NOT FOUND"))
	})
	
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
	"email": "test@gmail.com",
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
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJyb2xlIjoidXNlciIsImlzcyI6ImNoaXJweS1hY2Nlc3MiLCJzdWIiOiI3YWYxOTgyMi04OThkLTRmM2ItYWIzNy05ZWU0NDgzMDMwOTIiLCJleHAiOjE3ODY5MjkyODgsImlhdCI6MTc4NjkyNTY4OH0.bXj2dzPTpMv5oB0X0PyOYJM8N6F_rCCWMeM7AjJbDhU

{
	"body": "This is my fifth chirp"
}

POST http://localhost:8080/api/polka/webhooks
Authorization: ApiKey f271c81ff7084ee5b99a5091b42d486e

{
	"event": "user.upgraded",
	"data": {
		"user_id": "9901e13a-0e2f-40d0-8da6-efa52bb3bd71"
	}
}

GET http://localhost:8080/api/chirps?user_id=7af19822-898d-4f3b-ab37-9ee448303092&sort=desc

*/