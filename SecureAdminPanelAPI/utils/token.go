package utils

import (
	"SecureAdminPanelAPI/models"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtkey = []byte(os.Getenv("JWT_SECRET"))

type Claims struct {
	Email string
	Role  string
	jwt.RegisteredClaims
}

func GenerateAccessToken(u models.User) string {
	exp := time.Now().Add(5 * time.Minute)
	claims := &Claims{
		Email: u.Email,
		Role:  u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, _ := t.SignedString(jwtkey)
	return s
}
func GenerateRefreshToken(u *models.User) (string, int64) {
	exp := time.Now().Add(24 * time.Hour).Unix()
	claims := &Claims{
		Email: u.Email,
		Role:  u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate((time.Unix(exp, 0))),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, _ := t.SignedString(jwtkey)

	return s, exp
}
func ValidateToken(token string) (*Claims, bool) {
	claims := &Claims{}
	t, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		return jwtkey, nil
	})
	return claims, err == nil && t.Valid
}
