package main

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gofiber/contrib/websocket"
)

const compileTimeout = 10 * time.Minute

type RedisObject struct {
	Success bool
	Message string
	Wasm    string
}

type CompilerResponse struct {
	Id      string
	Success bool
	Message string
}

type InputProjectDir struct {
	CargoToml string
	MainRs    string
}

func compilerController() func(c *websocket.Conn) {
	return func(c *websocket.Conn) {
		log.Println(c.RemoteAddr(), "Connection opened for compile request!")
		for {
			mt, msg, err := c.ReadMessage()
			if err != nil {
				log.Println(c.RemoteAddr(), "Compile controller :: Error reading message:", err)
				return
			}
			log.Println(c.RemoteAddr(), "Received compile request!")

			projDir, err := ParseInputMessageAsProjectDirectory(msg)
			if err != nil {
				logAndSendCompileErrorToClient(c, mt, "no-id", "invalid compile input: ", err)
				continue
			}

			redisKey := FormRedisKey(projDir.CargoToml, projDir.MainRs)
			valueFromRedis := GetFromRedis(redisKey)
			foundInCache := len(valueFromRedis) != 0

			if err := c.WriteMessage(mt, []byte("Compiling")); err != nil {
				log.Println(c.RemoteAddr(), "Error writing status to client:", err)
				return
			}

			compileResponse := CompilerResponse{Id: redisKey}

			if foundInCache {
				var redisValue RedisObject
				if err := json.Unmarshal([]byte(valueFromRedis), &redisValue); err != nil {
					logAndSendCompileErrorToClient(c, mt, redisKey, "invalid cache value: ", err)
					continue
				}

				decodedMessage, err := base64Decoder(redisValue.Message)
				if err != nil {
					logAndSendCompileErrorToClient(c, mt, redisKey, "invalid cached message: ", err)
					continue
				}

				compileResponse.Success = redisValue.Success
				compileResponse.Message = string(decodedMessage)
			} else {
				compilationOutput := BuildWasmFromMainRS(projDir.CargoToml, projDir.MainRs)

				decodedMessage, err := base64Decoder(compilationOutput.Message)
				if err != nil {
					logAndSendCompileErrorToClient(c, mt, redisKey, "invalid compiler message: ", err)
					continue
				}

				compileResponse.Success = compilationOutput.Success
				compileResponse.Message = string(decodedMessage)

				redisValue, err := json.Marshal(compilationOutput)
				if err != nil {
					logAndSendCompileErrorToClient(c, mt, redisKey, "could not marshal cache value: ", err)
					continue
				}
				SetInRedis(redisKey, string(redisValue))
			}

			responseInJSON, err := json.Marshal(compileResponse)
			if err != nil {
				logAndSendCompileErrorToClient(c, mt, redisKey, "could not marshal response: ", err)
				continue
			}

			base64EncodedResponse := base64Encoder(string(responseInJSON))
			if err := c.WriteMessage(mt, []byte(base64EncodedResponse)); err != nil {
				log.Println(c.RemoteAddr(), "Error writing response to client:", err)
				continue
			}
			log.Println(c.RemoteAddr(), "Sent compile response!")
		}
	}
}

func logAndSendCompileErrorToClient(c *websocket.Conn, mt int, id string, appErrorMessage string, sysError error) {
	log.Println(c.RemoteAddr(), appErrorMessage, sysError)
	response := CompilerResponse{
		Id:      id,
		Success: false,
		Message: appErrorMessage + sysError.Error(),
	}
	responseJSON, err := json.Marshal(response)
	if err != nil {
		log.Println(c.RemoteAddr(), "could not marshal error response:", err)
		return
	}
	if err := c.WriteMessage(mt, []byte(base64Encoder(string(responseJSON)))); err != nil {
		log.Println(c.RemoteAddr(), "could not write error response:", err)
	}
}
