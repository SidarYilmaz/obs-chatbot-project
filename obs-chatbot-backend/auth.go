package main

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

//  Gerçek bir uygulamada bu, ortam değişkenlerinden alınmalıdır. os.Getenv("JWT_SECRET") .Kodun içinde yazılmamalıdır.
var jwtKey = []byte("my_secret_key")


type Claims struct {
	StudentNumber string `json:"student_number"`
	jwt.RegisteredClaims
}


func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}


func GenerateJWT(studentNumber string) (string, error) {
	
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		StudentNumber: studentNumber,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}
