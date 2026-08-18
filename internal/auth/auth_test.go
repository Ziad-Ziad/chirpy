package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

const secretKey1 = "Hello"
const secretKey2 = "World!"

// checks both successful and failed password verification.
func TestPasswordHashing(t *testing.T) {

	cases := []struct{
		name string
		hashPasswordInput string
		validatePasswordInput string
		isValid bool
	} {
		{
			name: "Test 1: Correct password",
			hashPasswordInput: "1234",
			validatePasswordInput: "1234",
			isValid: true,
		},
		{
			name: "Test 2: inCorrect password",
			hashPasswordInput: "1234",
			validatePasswordInput: "123",
			isValid: false,
		},
		{
			name: "Test 3: incorrect password",
			hashPasswordInput: "",
			validatePasswordInput: "1234",
			isValid: false,
		},
		{
			name: "Test 4: incorrect password",
			hashPasswordInput: "1234",
			validatePasswordInput: "",
			isValid: false,
		},
		{
			name: "Test 5: correct password",
			hashPasswordInput: "",
			validatePasswordInput: "",
			isValid: true,
		},
	}

	for _, c := range cases {

		t.Run(c.name, func(t *testing.T){
			hashedRealPassword, err := HashPassword(c.hashPasswordInput)

			if err != nil {
				t.Errorf("Unexepcted error: %v", err)
			}
			isValidPassword, err := CheckPasswordHash(c.validatePasswordInput, hashedRealPassword)

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if isValidPassword != c.isValid {
				t.Error("Invalid password")
			}

			// if c.validatePasswordInput == "" {
			// 	t.Log(hashedRealPassword)
			// }
		})
	}
}

// covers valid, incorrectly signed and expired tokens.
func TestMakeValidateJWT(t *testing.T) {

	newUUID, err := uuid.Parse("42d8513c-7305-4507-aebd-cf5d12513bed")

	if err != nil {
		t.Fatal(err)
	}

	cases := []struct{
		name string
		inputUserId uuid.UUID
		inputSecretKey string
		inputExpiresIn time.Duration

		inputValidateToken string
		inputValidateSecret string

		isValidToken bool
		isValidUser bool
		
	} {
		{
			name: "Test 1: Match",
			inputUserId: newUUID,
			inputSecretKey: secretKey1,
			inputExpiresIn: 20000 * time.Hour,

			inputValidateToken: "",
			inputValidateSecret: secretKey1,

			isValidToken: true,
		},
		{
			name: "Test 2: invalid token",
			inputUserId: newUUID,
			inputSecretKey: secretKey1,
			inputExpiresIn: 20000 * time.Hour,

			inputValidateToken: ".",
			inputValidateSecret: secretKey1,

			isValidToken: false,
		},
		{
			name: "Test 2: invalid secret",
			inputUserId: newUUID,
			inputSecretKey: secretKey1,
			inputExpiresIn: 20000 * time.Hour,

			inputValidateToken: "",
			inputValidateSecret: secretKey2,

			isValidToken: false,
		},
		{
			name: "Test 3: Expired token",
			inputUserId: newUUID,
			inputSecretKey: secretKey1,
			inputExpiresIn: -time.Second,

			inputValidateToken: "",
			inputValidateSecret: secretKey1,

			isValidToken: false,
		},

		{
			name: "Test 3: Invalid UUID, hardcoded",
			inputUserId: newUUID,
			inputSecretKey: secretKey1,
			inputExpiresIn: -time.Second,

			inputValidateToken: "",
			inputValidateSecret: secretKey1,

			isValidToken: false,
		},

	}


	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {

			newToken, err := MakeJWT(c.inputUserId, c.inputSecretKey, c.inputExpiresIn)
			if err != nil {
				t.Fatal(err)
			}

			newFullToken := newToken+c.inputValidateToken

			parsedUUID, err := ValidateJWT(newFullToken, c.inputValidateSecret)

			if c.isValidToken {

				if err != nil {
					t.Log(err)
					t.Fatalf("expected valid token, but got error: %v", err)
				}

				if parsedUUID == uuid.Nil {
					t.Fatalf("expected valid UUID %v, but got: %v", c.inputUserId, parsedUUID)
				}

				if c.inputUserId != parsedUUID {
					t.Errorf("Expected user ID: %v, Got: %v", c.inputUserId, parsedUUID)
				}

			} else {
				// t.Log(err)
				if err == nil {
					t.Fatalf("expected error to be invalid")
				}
			}
		})
	}
}

// TestForgedJWTAlg makes sure a token using the none algorithm in the jwt header is rejected.
func TestForgedJWTAlg(t *testing.T)  {

	//   "alg": "none", other fields are valid
	invalidToken := "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJyb2xlIjoidXNlciIsImlzcyI6ImNoaXJweS1hY2Nlc3MiLCJzdWIiOiI0MmQ4NTEzYy03MzA1LTQ1MDctYWViZC1jZjVkMTI1MTNiZWQiLCJleHAiOjE4NTg4MDk4MzksImlhdCI6MTc4NjgwOTgzOX0."

	_, err := ValidateJWT(invalidToken, secretKey1)
	if !strings.Contains(err.Error(), "Invalid sigining alogrithm") {
		t.Fatal(err)
	}
}