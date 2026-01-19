package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtsecret = []byte("key")

type Claims struct {
	Userid string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func Generatetoken(userid string, role string) (string, error) {
	claims := Claims{
		Userid: userid,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtsecret)
}

func Parsetoken(tokenstring string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenstring,
		&Claims{},
		func(t *jwt.Token) (interface{}, error) {
			return jwtsecret, nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil

}
