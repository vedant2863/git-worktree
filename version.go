package main

import (
	"encoding/json"
	"net/http"
)

func versionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"version": "1.1.0",
		"name":    "Go Task API",
	})
}
