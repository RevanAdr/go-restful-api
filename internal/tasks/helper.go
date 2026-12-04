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
	result, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}))

	if err != nil {
		log.Fatal(err)
	}

	if !result.Valid {
		log.Fatal("invalid token")
	}

	claims, err := result.Claims.GetSubject()
	if err != nil {
		log.Fatal("unexpected claims format")
	}

	id, err := strconv.Atoi(claims)
	if err != nil {
		log.Fatal(err)
	}

	return id
}
