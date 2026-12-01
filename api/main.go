package main

import (
	"api/history"
	"api/internal"
	"api/requestrun"
	"log/slog"
	"net/http"
)

func setupRoutes() {
	http.HandleFunc("/upload", internal.UploadFile)
	http.HandleFunc("/requestrun", requestrun.RequestRun)
	http.HandleFunc("/history", history.GetHistory)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		slog.Error("Encountered error", "error", err)
	}
}

func main() {
	setupRoutes()
}
