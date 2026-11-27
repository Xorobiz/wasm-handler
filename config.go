package main

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultWSPort           = "3001"
	defaultRedisHost        = "redis:6379"
	defaultRedisDB          = 0
	defaultRedisKeyLifetime = 24 * time.Hour
)

var wsPort = defaultWSPort
var redisHost = defaultRedisHost
var redisPassword = ""
var redisDb = defaultRedisDB
var redisKeyLifetime = defaultRedisKeyLifetime

func init() {
	if err := godotenv.Load(".env"); err != nil && !os.IsNotExist(err) {
		log.Println("Unable to load .env file:", err)
	}

	if value := os.Getenv("WS_PORT"); value != "" {
		wsPort = value
	}
	if value := os.Getenv("REDIS_HOST"); value != "" {
		redisHost = value
	}
	redisPassword = os.Getenv("REDIS_PASSWORD")

	if value := os.Getenv("REDIS_DB"); value != "" {
		db, err := strconv.Atoi(value)
		if err != nil || db < 0 {
			log.Println("Invalid REDIS_DB; using default:", defaultRedisDB)
		} else {
			redisDb = db
		}
	}

	if value := os.Getenv("REDIS_KEY_LIFETIME"); value != "" {
		lifetime, err := time.ParseDuration(value)
		if err != nil || lifetime <= 0 {
			log.Println("Invalid REDIS_KEY_LIFETIME; using default:", defaultRedisKeyLifetime)
		} else {
			redisKeyLifetime = lifetime
		}
	}
}
