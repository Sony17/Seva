package utils

import (
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt"
)

func GenerateToken(userID uint, role string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"iat":     time.Now().Unix(),                        // Issued At
		"jti":     fmt.Sprintf("%d", time.Now().UnixNano()), // Unique identifier
		"exp":     time.Now().Add(24 * time.Hour).Unix(),    // Expiry
	})

	jwt_signing_key := []byte(os.Getenv("JWT_SIGNING_KEY"))

	if len(jwt_signing_key) == 0 {
		log.Fatalf("JWT_SIGNING_KEY not set in .env file")
	}
	// Print the JWT key for debugging purposes (remove in production)
	fmt.Println("JWTKey:", string(jwt_signing_key))

	return token.SignedString(jwt_signing_key)
}

func ValidateToken(tokenString string) (jwt.MapClaims, error) {
	jwt_signing_key := []byte(os.Getenv("JWT_SIGNING_KEY"))

	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwt_signing_key, nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
