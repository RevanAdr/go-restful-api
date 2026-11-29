package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type env struct {
	username string
	password string
	port     int
	db       string
}

func NewGormConfig() *gorm.DB {
	if err := godotenv.Load(".env"); err != nil {
		panic(err)
	}

	fPort, err := strconv.Atoi(os.Getenv("MYSQL_PORT"))
	if err != nil {
		panic(err)
	}
	env := env{
		username: os.Getenv("MYSQL_USER"),
		password: os.Getenv("MYSQL_PASSWORD"),
		port:     fPort,
		db:       os.Getenv("MYSQL_DB"),
	}
	dsn := fmt.Sprintf("%s:%s@tcp(127.0.0.1:%d)/%s?charset=utf8mb4&parseTime=True", env.username, env.password, env.port, env.db)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	return db
}
