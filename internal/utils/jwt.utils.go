package utils

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func CreateJwtToken(id string) (string, error) {
	claims := jwt.MapClaims{
		"id":  id,
		"exp": jwt.NewNumericDate(time.Unix(1516239022, 0)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	ss, err := token.SignedString([]byte(os.Getenv("SECRET_KEY")))

	if err != nil {
		return "", fmt.Errorf("failed to parse token %v", err)
	}
	return ss, nil
}

func VerifyJwtToken(tokenString string) error {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return os.Getenv("SECRET_KEY"), nil
	})

	if err != nil {
		return fmt.Errorf("invalid token")
	}

	if !token.Valid {
		return fmt.Errorf("invalid token")
	}

	return nil
}
