package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type cfg struct {
	DbUrl         string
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
		JwtSecret:     []byte(jwtSecret),
		JwtAccessTtl:  time.Duration(jwtAccess) * time.Minute,
		JwtRefreshTtl: time.Duration(jwtRefresh) * time.Hour,
	}, nil
}
