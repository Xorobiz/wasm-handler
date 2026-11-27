package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/gofiber/contrib/websocket"
)

const formatterTimeout = 30 * time.Second

type FormatResponse struct {
	Success bool
	Data    string
}

func fileFormatterController() func(c *websocket.Conn) {
	return func(c *websocket.Conn) {
		log.Println(c.RemoteAddr(), "Connection opened for format request!")
		c.SetCloseHandler(func(code int, text string) error {
			log.Printf("WebSocket connection for format closed with code %d and text: %s", code, text)
			return nil
		})
		for {
			mt, msg, err := c.ReadMessage()
			if err != nil {
				log.Println(c.RemoteAddr(), "Format controller :: Error reading message:", err)
				return
			}
			if mt == websocket.CloseMessage {
				return
			}
			log.Println(c.RemoteAddr(), "Received format request!")

			input, err := base64Decoder(string(msg))
			if err != nil {
				logAndSendFormatErrorToClient(c, mt, "invalid base64 input: ", err)
				continue
			}

			ctx, cancel := context.WithTimeout(context.Background(), formatterTimeout)
			result, err := runFormatterWithContext(ctx, string(input))
			cancel()
			if err != nil {
				logAndSendFormatErrorToClient(c, mt, "formatting failed: ", err)
				continue
			}

			response := FormatResponse{
				Success: true,
				Data:    base64Encoder(string(result)),
			}
			responseJSON, err := json.Marshal(response)
			if err != nil {
				logAndSendFormatErrorToClient(c, mt, "could not marshal response: ", err)
				continue
			}

			base64EncodedResponse := base64Encoder(string(responseJSON))
			if err := c.WriteMessage(mt, []byte(base64EncodedResponse)); err != nil {
				log.Println(c.RemoteAddr(), "Error writing to client:", err)
				continue
			}
			log.Println(c.RemoteAddr(), "Sent format response!")
		}
	}
}

func logAndSendFormatErrorToClient(c *websocket.Conn, mt int, appErrorMessage string, sysError error) {
	log.Println(c.RemoteAddr(), appErrorMessage, sysError)
	response := FormatResponse{
		Success: false,
		Data:    base64Encoder(appErrorMessage + sysError.Error()),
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
