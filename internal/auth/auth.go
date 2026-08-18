package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// HashPassword creates the password hash
func HashPassword(password string) (string, error) {

	hashedPassword, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", errors.New("Failed to hash the password: " + err.Error())
	}

	return hashedPassword, nil
}

// CheckPasswordHash verifies a password against a stored hashed password (Argon2id uses a new salt for each password so cant use HashPassword to verify that).
func CheckPasswordHash(password string, hash string) (bool, error) {

	valid, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, err
	}

	return valid, nil
}

func availableRoles() map[string]struct{} {

	return map[string]struct{} {
		"admin": {},
		"user": {},
	}
}

type userClaim struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// MakeJWT creates the an access token returned after login
func MakeJWT(userId uuid.UUID, secretKey string, expiresIn time.Duration) (string, error) {

	roles := availableRoles()
	if _, ok := roles["user"]; !ok {
		return "", errors.New("Invalid role")
	}

	newClaim := userClaim{
		Role: "user",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "chirpy-access",
			IssuedAt: jwt.NewNumericDate(time.Now().UTC()),
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(expiresIn)),
			Subject: userId.String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, newClaim)
	signedToken, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}


/* IMPORTANT:
1. The fields in the custom claims have to begin with a capital letter
2. Need to add a json tag
3. !!! Need to pass the claim to parse with a pointer!!!!
*/
// ValidateJWT verifies the signature and claims then returns the user ID from the subject.
func ValidateJWT(tokenString string, secretKey string) (uuid.UUID, error) {
	claim := userClaim{}

	token, err := jwt.ParseWithClaims(tokenString, &claim, func(t *jwt.Token) (any, error) {

		// only accept HMAC signed tokens, this prevents accepting a token with a different signing method
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("Invalid sigining alogrithm")
		}

		return []byte(secretKey), nil
	})

	if err != nil {
		return uuid.Nil, err
	}

	if isValid := token.Valid; !isValid {
		return uuid.Nil, errors.New("Invalid token")
	}

	UserId, err := uuid.Parse(claim.RegisteredClaims.Subject)
	if err != nil {
		return uuid.Nil, err
	}

	return UserId, nil
}

// GetBearerToken extracts a Bearer token from the Authorization header.
func GetBearerToken(headers http.Header) (string, error) {

	token := headers.Get("Authorization")

	if token == "" {
		return "", errors.New("No token or Authorization header")
	}

	tokenString, found := strings.CutPrefix(token, "Bearer ")
	if !found {
		return "", errors.New("Invalid authorization header")
	}

	return tokenString, nil
}

// MakeRefreshToken generates an opaque hex stateful token
func MakeRefreshToken() string {

	rawBytes := [32]byte{}
	/* Read calls io.ReadFull on Reader and crashes the program irrecoverably if an error is returned.
	 The default Reader uses operating system APIs that are documented to never return an error on all but legacy Linux systems.
*/

	rand.Read(rawBytes[:])

	randString := hex.EncodeToString(rawBytes[:])

	return randString
}

// GetApiKey extracts the API key in the payment processor webhook.
func GetApiKey(headers http.Header) (string, error) {

	token := headers.Get("Authorization")
	if token == "" {
		return "", errors.New("No token or Authorization header")
	}

	tokenString, found := strings.CutPrefix(token, "ApiKey ")
	if !found {
		return "", errors.New("Invalid authorization header")
	}

	return tokenString, nil
}