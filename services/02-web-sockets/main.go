package main

import (
	"fmt"
	logger "log/slog"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func handleWebsocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Error(fmt.Sprintf("error upgrading http to websocket: %v", err))
	}
	defer conn.Close()

	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			logger.Error((fmt.Sprintf("error reading message: %v", err)))
			return
		}

		fmt.Println("received message from client: ", string(message))
		time.Sleep(2 * time.Second)
		if err := conn.WriteMessage(messageType, []byte(fmt.Sprintf("response from server: %s", string(message)))); err != nil {
			logger.Error(fmt.Sprintf("error writing message: %v", err))
			return
		}
	}
}

func main() {
	http.HandleFunc("/ws", handleWebsocket)
	logger.Info("successfully started websocket server")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		logger.Error(fmt.Sprintf("error starting websocket server: %v", err))
	}
}
