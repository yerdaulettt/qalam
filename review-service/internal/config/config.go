package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type cfg struct {
	DbUrl         string
	RabbitUrl     string
	JwtSecret     []byte
	JwtAccessTtl  time.Duration
	JwtRefreshTtl time.Duration
}

func NewConfig() (cfg, error) {
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbName := getEnv("DB_NAME", "review_service")

	rUser := getEnv("RABBITMQ_USER", "guest")
	rPassword := getEnv("RABBITMQ_PASSWORD", "guest")
	rHost := getEnv("RABBITMQ_HOST", "localhost")
	rPort := getEnv("RABBITMQ_PORT", "5672")
	jwtSecret := os.Getenv("JWT_SECRET")

	if dbUser == "" || dbPassword == "" || jwtSecret == "" {
		return cfg{}, errEnv
	}

	jwtAccess, err := strconv.Atoi(os.Getenv("JWT_ACCESS_TTL"))
	if err != nil {
		jwtAccess = 15
	}

	jwtRefresh, err := strconv.Atoi(os.Getenv("JWT_REFRESH_TTL"))
	if err != nil {
		jwtRefresh = 24
	}

	return cfg{
		DbUrl:         fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPassword, dbHost, dbPort, dbName),
		RabbitUrl:     fmt.Sprintf("amqp://%s:%s@%s:%s/", rUser, rPassword, rHost, rPort),
		JwtSecret:     []byte(jwtSecret),
		JwtAccessTtl:  time.Duration(jwtAccess) * time.Minute,
		JwtRefreshTtl: time.Duration(jwtRefresh) * time.Hour,
	}, nil
}
