package tasks

import (
	"log"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
)

func ToResponses(entities []Task) []Response {
	var results []Response
	for _, v := range entities {
		result := Response{
			Task_name:   v.Task_name,
			Task_detail: v.Task_detail,
		}
		results = append(results, result)
	}
	return results
}

func ParseTokenGetId(token string, secret []byte) int {
	claims := &Claims{}
	t, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		log.Fatal(err)
	}

	if !t.Valid {
		log.Fatal("unvalid method!")
	}

	id, err := strconv.Atoi(claims.Subject)
	if err != nil {
		log.Fatal(err)
	}

	return id
}
