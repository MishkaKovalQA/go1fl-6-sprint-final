package handlers

import (
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func GetHtmlHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	http.ServeFile(w, r, "index.html")
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	_, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "Error parsing template", http.StatusInternalServerError)
		return
	}

	file, handler, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Error retrieving file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	fileData, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Error reading file", http.StatusInternalServerError)
		return
	}

	convertedText, err := service.ConvertTextToMorseCodeOrViceVersa(string(fileData))
	if err != nil {
		http.Error(w, "Error converting text", http.StatusInternalServerError)
		return
	}

	timestamp := time.Now().UTC().Format("2006-01-02T15-04-05Z")
	ext := filepath.Ext(handler.Filename)
	fileName := timestamp + ext

	outputFile, err := os.Create(fileName)
	if err != nil {
		http.Error(w, "Error creating output file", http.StatusInternalServerError)
		return
	}
	defer outputFile.Close()

	_, err = outputFile.WriteString(convertedText)
	if err != nil {
		http.Error(w, "Error writing to output file", http.StatusInternalServerError)
		return
	}

	w.Write([]byte(convertedText))
}
