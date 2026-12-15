package model

import (
	"github.com/golang-jwt/jwt"
)

type User struct {
	Username string `json:"username,omitempty" gorm:"primaryKey"`
	Password string `json:"password,omitempty" gorm:"not null"`
}

type Claims struct {
	Username string `json:"username"`
	jwt.StandardClaims
}
