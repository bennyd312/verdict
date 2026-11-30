package internal

import (
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
)

func UploadFile(w http.ResponseWriter, r *http.Request) {
	slog.Info("File upload endpoint hit")

	r.ParseMultipartForm(10 << 20)

	file, handler, err := r.FormFile("myFile")
	if err != nil {
		slog.Error("Error retrieving file")
		log.Fatal(err)
	}
	defer file.Close()
	slog.Info("Uploaded File: %+v\n", "filename", handler.Filename)
	slog.Info("File Size: %+v\n", "size", handler.Size)
	slog.Info("MIME Header: %+v\n", "header", handler.Header)

	tempFile, err := os.CreateTemp("temp-images", "upload-*.py")
	if err != nil {
		log.Fatalf("Error creating temp file: %v", err)
	}

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	_, err1 := tempFile.Write(fileBytes)
	if err1 != nil {
		log.Fatalf("Error writing to temp file: %v", err)
	}
	slog.Info("Successfully Uploaded File\n")

}
