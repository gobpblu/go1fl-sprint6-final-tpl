package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"go1fl-sprint6-final/internal/service"
)

func HandleMain(w http.ResponseWriter, r *http.Request) {
	f, err := os.Open("index.html")
	if err != nil {
		errMessage := fmt.Sprintf("ошибка при открытии файла: %s", err.Error())
		http.Error(w, errMessage, http.StatusInternalServerError)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if _, err := io.Copy(w, f); err != nil {
		http.Error(w, "ошибка при отправке файла", http.StatusInternalServerError)
	}
}

func HandleUpload(w http.ResponseWriter, r *http.Request) {
	f, _, err := r.FormFile("myFile")
	if err != nil {
		errorStr := fmt.Sprintf("ошибка при извлечении файла: %s", err.Error())
		http.Error(w, errorStr, http.StatusInternalServerError)
		return
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		errorStr := fmt.Sprintf("ошибка при чтении файла: %s", err.Error())
		http.Error(w, errorStr, http.StatusInternalServerError)
		return
	}

	convertedData := service.AutoConvert(string(data))
	newFileName := fmt.Sprintf("%s.txt", time.Now().UTC().String())

	newFile, err := os.OpenFile(newFileName, os.O_CREATE|os.O_WRONLY, 0755)
	if err != nil {
		errorStr := fmt.Sprintf("ошибка при создании файла: %s", err.Error())
		http.Error(w, errorStr, http.StatusInternalServerError)
		return
	}
	defer newFile.Close()

	convertedByteData := []byte(convertedData)
	newFile.Write(convertedByteData)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(convertedByteData)
}
