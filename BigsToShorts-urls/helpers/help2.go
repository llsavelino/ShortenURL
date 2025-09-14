package helpers

import (
	"encoding/json"
	"net/http"
)

func JsonError(rw http.ResponseWriter, status int, msg string) {
	rw.Header().Set("Content-Type", "application/json; charset=utf-8")
	rw.WriteHeader(status)
	_ = json.NewEncoder(rw).Encode(map[string]any{
		"error":  msg,
		"status": status,
	})
}
