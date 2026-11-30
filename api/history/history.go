package history

import (
	"log/slog"
	"net/http"
)

func GetHistory(w http.ResponseWriter, r *http.Request) {
	//given a user, returns run history for that user
	slog.Info("Here should return history for user!")
	w.Write([]byte("Here you get user history"))
}
