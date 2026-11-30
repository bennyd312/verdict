package requestrun

import (
	"log/slog"
	"net/http"
)

func RequestRun(w http.ResponseWriter, r *http.Request) {
	//given userId and string code input, requests code execution
	slog.Info("Running request for user", "userId", "input")
	w.Write([]byte("Process user request for code run"))
}
