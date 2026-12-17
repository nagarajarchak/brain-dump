package main

import (
	"encoding/json"
	logger "log/slog"
	"net/http"
	"os"
)

type User struct {
	UserId    string `json:"user_id"`
	Name      string `json:"name"`
	EmailId   string `json:"email_id"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
}

func getUser(w http.ResponseWriter, r *http.Request) {
	logger.Info("Received request: /user")
	
	user := User{Name: "sample-name",}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
	
	logger.Info("Returning response: /user")
}

func main() {
	http.Handle("/user", http.HandlerFunc(getUser))
	
	if err := http.ListenAndServe("localhost:8080", nil); err != nil {
		logger.Error("Error spinning up server: %v", err)
		os.Exit(1)
	}
}