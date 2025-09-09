package handlers

import (
	"encoding/json"
	"net/http"
	"os"
)

func handleMain(w http.ResponseWriter, r *http.Request) {
	fileBytes, err := os.ReadFile("../index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data, err := json.Marshal(fileBytes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write(data)
}
