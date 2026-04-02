package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server представляет собой обертку над HTTP-сервером
// она объединяет механизмы логирования и управления сетевыми соединениями
type Server struct {
	//logger отвечает за запись системных событий и ошибок
	logger *log.Logger
	// server инсапсулирует настройки ListenAndServe и параметры таймаутов
	server *http.Server
}

// NewServer инициализирует экземпляр сервера с настроенными маршрутами и таймаутами
// Аргумент logger используется для фиксации системных ошибок,
// а аргумент addr определяет порт прослушивания
func NewServer(logger *log.Logger, addr string) *Server {
	// инициализируем стандартный мультиплексор для маршрутизации запросов
	mux := http.NewServeMux()

	// регистрация обработчиков для корневого пути и загрузки файлов
	mux.HandleFunc("/", handlers.HandleHTML)
	mux.HandleFunc("/upload", handlers.HandleUpload)

	// конфигурация HTTP-сервера с жесткими таймаутами для предотвращения
	// утечки ресурсов
	server := &http.Server{
		Addr:         ":" + addr,       // склеиваем двоетичие и полученный порт
		Handler:      mux,              //
		ErrorLog:     logger,           //
		ReadTimeout:  5 * time.Second,  // ограничение времени на чтение запроса клиента
		WriteTimeout: 10 * time.Second, // ограничение времени на формирование ответа
		IdleTimeout:  15 * time.Second, // время жизни простаивающего соединения
	}

	return &Server{
		logger: logger,
		server: server,
	}
}

// Start запускает прослушивание портов и обработку входящих запросов
// метод блокирует выполнение до возникновения ошибки или завершения
// работы сервера
func (s *Server) Start() error {
	return s.server.ListenAndServe()
}
