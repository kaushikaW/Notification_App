package auth

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
)


type Claims struct {

	UserID int64 `json:"userId"`

	Username string `json:"username"`

	Roles []string `json:"roles"`

	jwt.RegisteredClaims
}


func ValidateToken(
	tokenString string,
	secret string,
) (*Claims,error){


	token,err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(token *jwt.Token)(interface{},error){

			if _,ok := token.Method.(*jwt.SigningMethodHMAC); !ok {

				return nil,errors.New("invalid signing method")
			}

			return []byte(secret),nil
		},
	)


	if err != nil {
		return nil,err
	}


	if claims,ok := token.Claims.(*Claims); ok && token.Valid {

		return claims,nil
	}


	return nil,errors.New("invalid token")
}