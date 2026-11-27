package main

import (
	"encoding/json"

	"github.com/go-redis/redis"
)

var rdb *redis.Client

func InitialiseRedis() {
	rdb = redis.NewClient(&redis.Options{
		Addr:     redisHost,
		Password: redisPassword,
		DB:       redisDb,
	})
	if _, err := rdb.Ping().Result(); err != nil {
		logFatal("Redis :: Failed to connect to Redis:", err)
	}
}

func RedisConnected() bool {
	_, err := rdb.Ping().Result()
	return err == nil
}

func GetRedisClient() *redis.Client {
	return rdb
}

func SetInRedis(key string, value string) {
	if err := GetRedisClient().Set(key, value, redisKeyLifetime).Err(); err != nil {
		logError("Redis :: Unable to set key:", key, err)
	}
}

func GetFromRedis(key string) string {
	val, err := GetRedisClient().Get(key).Result()
	if err == redis.Nil {
		return ""
	}
	if err != nil {
		logError("Redis :: Unable to get key:", key, err)
	}
	return val
}

func FormRedisKey(cargoToml string, mainRs string) string {
	project := InputProjectDir{CargoToml: cargoToml, MainRs: mainRs}
	encoded, err := json.Marshal(project)
	if err != nil {
		return ""
	}
	return Sha256Hex(string(encoded))
}
