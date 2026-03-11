package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func HtmlHandler(w http.ResponseWriter, r *http.Request) {
	// Путь к файлу с HTML
	fileName := "./index.html"

	// Открываем файл
	file, err := os.Open(fileName)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}
	defer file.Close()

	// Читаем содержимое файла
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Error reading file", http.StatusInternalServerError)
		return
	}

	// Отправляем содержимое файла в ответ
	w.Write(data)
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Проверяем, что запрос содержит данные формы
	if err := r.ParseMultipartForm(0); err != nil {
		http.Error(w, "Error parsing form", http.StatusInternalServerError)
		return
	}

	// Получаем файл из данных формы
	file, handler, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "No file uploaded", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Читаем данные файла
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Error reading file", http.StatusInternalServerError)
		return
	}
	// Проверяем, чтобы файл не был пустым
	if len(data) == 0 {
		http.Error(w, "File empty", http.StatusBadRequest)
		return
	}

	resp := service.CheckAndConvert(string(data))
	w.Write([]byte(resp))

	// Формируем название будущего файла из текущего времени
	nameFile := time.Now().UTC().String()
	// Получаем расширение переданного файла в заросе
	extension := filepath.Ext(handler.Filename)
	// Создаем новый файл
	newFile, err := os.Create(nameFile + extension)
	if err != nil {
		http.Error(w, "Error create file", http.StatusInternalServerError)
		return
	}
	defer newFile.Close()

	// Записываем данные в созданный файл
	if _, err := newFile.WriteString(resp); err != nil {
		http.Error(w, "Error write file", http.StatusInternalServerError)
		return
	}

}
