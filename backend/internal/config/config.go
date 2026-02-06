// internal/config/config.go
package config

import (
    "os"
    "github.com/joho/godotenv"
)

type Config struct {
    DBHost          string
    DBPort          string
    DBUser          string
    DBPassword      string
    DBName          string
    JWTSecret       string
    ExerciseDBURL   string
    Port            string
}

func Load() (*Config, error) {
    godotenv.Load()
    
    return &Config{
        DBHost:        os.Getenv("DB_HOST"),
        DBPort:        os.Getenv("DB_PORT"),
        DBUser:        os.Getenv("DB_USER"),
        DBPassword:    os.Getenv("DB_PASSWORD"),
        DBName:        os.Getenv("DB_NAME"),
        JWTSecret:     os.Getenv("JWT_SECRET"),
        ExerciseDBURL: os.Getenv("EXERCISEDB_API_URL"),
        Port:          os.Getenv("PORT"),
    }, nil
}