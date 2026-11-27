package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"log"
)

func ParseInputMessageAsProjectDirectory(message []byte) (InputProjectDir, error) {
	var projDir InputProjectDir
	if err := json.Unmarshal(message, &projDir); err != nil {
		return projDir, err
	}

	decodedCargoToml, err := base64Decoder(projDir.CargoToml)
	if err != nil {
		return projDir, err
	}
	projDir.CargoToml = string(decodedCargoToml)

	decodedMainRs, err := base64Decoder(projDir.MainRs)
	if err != nil {
		return projDir, err
	}
	projDir.MainRs = string(decodedMainRs)

	return projDir, nil
}

func Sha256Hex(input string) string {
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:])
}

func base64Decoder(input string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(input)
}

func base64Encoder(input string) string {
	return base64.StdEncoding.EncodeToString([]byte(input))
}

func logError(prefix string, key string, err error) {
	log.Println(prefix, key, "due to:", err.Error())
}

func logFatal(prefix string, err error) {
	log.Fatal(prefix, err.Error())
}
