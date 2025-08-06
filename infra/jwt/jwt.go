// pkg/jwt/jwt.go
package jwtutil

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// var jwtSecret = config.AppConfig1.AuthConfig.JWTSecret

func GenerateJWT(email string, jwtSecret string) (string, error) {
	claims := jwt.MapClaims{
		"email": email,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

func ValidateJWT(tokenString string, jwtSecret string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})
}
