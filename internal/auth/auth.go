package auth

import (
	"errors"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func HashPassword(password string) (string, error) {

	hashedPassword, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", errors.New("Failed to hash the password: " + err.Error())
	}

	return hashedPassword, nil
}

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
	role string
	jwt.RegisteredClaims
}

func MakeJWT(userId uuid.UUID, secretKey string, expiresIn time.Duration) (string, error) {

	roles := availableRoles()
	if _, ok := roles["user"]; !ok {
		return "", errors.New("Invalid role")
	}

	newClaim := userClaim{
		role: "user",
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

func ValidateJWT(tokenString string, secretKey string) (uuid.UUID, error) {
	claim := userClaim{}

	token, err := jwt.ParseWithClaims(tokenString, claim, func(t *jwt.Token) (any, error) {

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
		return uuid.Nil, nil
	}

	return UserId, nil

}