package catalog

import (
	"encoding/json"
	"net/http"
)

func WriteJson(w http.ResponseWriter, status int, responses any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(responses)
}
