package tasks

import "github.com/golang-jwt/jwt/v5"

type Request struct {
	Task_name   string `json:"task_name,omitempty"`
	Task_detail string `json:"task_detail,omitempty"`
}

type Response struct {
	Task_name   string `json:"task_name,omitempty"`
	Task_detail string `json:"task_detail,omitempty"`
}

type Claims struct {
	jwt.RegisteredClaims
}
