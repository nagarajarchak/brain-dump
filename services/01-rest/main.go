package main

import (
	"context"
	"encoding/json"
	"fmt"
	logger "log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

type User struct {
	UserId    string    `json:"user_id"`
	Name      string    `json:"name"`
	EmailId   string    `json:"email_id"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

func initDatabase() (*pgx.Conn, error) {
	user, password, host, port, db := "", "", "", "", ""
	pg, err := pgx.Connect(context.Background(), fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, password, host, port, db))
	if err != nil {
		return nil, err
	}
	return pg, nil
}

func getUser(w http.ResponseWriter, r *http.Request) {
	logger.Info("Received request: /user")

	conn, err := initDatabase()
	if err != nil {
		logger.Error(fmt.Sprintf("error connecting to postgres: %v", err))
	}

	rows, err := conn.Query(context.Background(), "select * from users")
	if err != nil {
		logger.Error(fmt.Sprintf("error retrieving users from db: %v", err))
	}

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(&user.UserId, &user.Name, &user.EmailId, &user.IsActive, &user.CreatedAt)
		if err != nil {
			logger.Error(fmt.Sprintf("error while parsing users from db: %v", err))
		}
		users = append(users, user)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(users)

	logger.Info("Returning response: /user")
}

func main() {
	logger.Debug("starting brain-drump server ...")
	http.Handle("/user", http.HandlerFunc(getUser))
	if err := http.ListenAndServe("localhost:8081", nil); err != nil {
		logger.Error(fmt.Sprintf("Error spinning up server: %v", err))
		os.Exit(1)
	}
}
