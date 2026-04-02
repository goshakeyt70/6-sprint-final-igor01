package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// HandleHTML возвращает клиенту статическую HTML-страницу index.html
// допускаются только запросы с методом GET
func HandleHTML(w http.ResponseWriter, r *http.Request) {
	// валидация метода: сервер отдает страницу только по запросу чтения (GET)
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// установка MIME-типа для корректной интерпретации контента браузером
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")

	// передача файла из файловой системы в поток ответа
	http.ServeFile(w, r, "./index.html")
}

// HandleUpload принимает файл через POST-запрос, конвертирует
// его содержимое в азбуку Морзе и сохраняет результат на сервере
func HandleUpload(w http.ResponseWriter, r *http.Request) {
	// допускается только методв POST для загрузки данных
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// ограничение объема памяти (5 МБ) для разбора multipart-формы
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		http.Error(w, "Unable to parse form", http.StatusInternalServerError)
		return
	}

	// извлечение файла по ключу "myFile", заданному в HTML-форме
	file, fileInformation, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "failed to retrieve file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	fileContents, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}

	// бизнес-логика: конвертация текста в формат азбуки Морзе
	convertedString, err := service.ConvertingTextToMorseCode(string(fileContents))
	if err != nil {
		http.Error(w, "conversion failed", http.StatusInternalServerError)
		return
	}

	// формирование уникального имени файла на основе текущего времени
	// и расширения оригинала
	currentTime := time.Now().UTC().Format("20060102_150405")
	fileExtension := filepath.Ext(fileInformation.Filename)
	newFileTitle := currentTime + fileExtension

	// сохранение результата на диск с правами доступа 0644 (чтение/запись для владельца)
	if err := os.WriteFile(newFileTitle, []byte(convertedString), 0755); err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}

	//устанавливаем тип ответа (сообщаем браузеру, что отправляем текст)
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")

	// явно указываем статус 200 ОК
	w.WriteHeader(http.StatusOK)

	// отправляем результат (тело ответа) клиенту
	if _, err = w.Write([]byte(convertedString)); err != nil {
		// если клиент внезапно закрыл вкладку, логируем это событие на сервере
		log.Printf("failed to write response: %v", err)
	}
}
