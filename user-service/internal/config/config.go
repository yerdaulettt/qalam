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
	dbName := getEnv("DB_NAME", "user_service")
	jwtSecret := os.Getenv("JWT_SECRET")

	if dbPassword == "" || dbUser == "" || jwtSecret == "" {
		return cfg{}, errEnv
	}

	jwtAccessTtl, err := strconv.Atoi(os.Getenv("JWT_ACCESS_TTL"))
	if err != nil {
		jwtAccessTtl = 15
	}

	jwtRefreshTtl, err := strconv.Atoi(os.Getenv("JWT_REFRESH_TTL"))
	if err != nil {
		jwtRefreshTtl = 24
	}

	cfg := cfg{
		DbUrl:         fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPassword, dbHost, dbPort, dbName),
		JwtSecret:     []byte(jwtSecret),
		JwtAccessTtl:  time.Minute * time.Duration(jwtAccessTtl),
		JwtRefreshTtl: time.Hour * time.Duration(jwtRefreshTtl),
	}

	return cfg, nil
}
