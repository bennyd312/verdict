package main

import (
	"log/slog"
	"net/http"
	"verdict/api/history"
	"verdict/api/internal"
	"verdict/api/requestrun"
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
