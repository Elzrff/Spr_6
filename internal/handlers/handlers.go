package handlers

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	http.ServeFile(w, r, "index.html")
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		log.Printf("Error retrieving the file: %v", err)
		http.Error(w, "Error retrieving the file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		log.Printf("Error reading the file: %v", err)
		http.Error(w, "Error reading the file", http.StatusInternalServerError)
		return
	}

	content := string(fileBytes)

	result, err := service.ConvertText(content)
	if err != nil {
		log.Printf("Error converting content: %v", err)
		http.Error(w, "Error converting content", http.StatusInternalServerError)
		return
	}

	timestamp := time.Now().UTC().String()
	originalExt := filepath.Ext(header.Filename)

	safeTimestamp := strings.ReplaceAll(timestamp, ":", "-")
	safeTimestamp = strings.ReplaceAll(safeTimestamp, " ", "_")

	outputFilename := "result_" + safeTimestamp + originalExt

	outputFile, err := os.Create(outputFilename)
	if err != nil {
		log.Printf("Error creating output file: %v", err)
		http.Error(w, "Error creating output file", http.StatusInternalServerError)
		return
	}
	defer outputFile.Close()

	_, err = outputFile.WriteString(result)
	if err != nil {
		log.Printf("Error writing to output file: %v", err)
		http.Error(w, "Error writing to output file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	response := "Конвертация завершена успешно!\n\n" +
		"Исходный файл: " + header.Filename + "\n" +
		"Результат сохранен в: " + outputFilename + "\n\n" +
		"Исходный текст:\n" + content + "\n\n" +
		"Результат конвертации:\n" + result

	w.Write([]byte(response))
}
