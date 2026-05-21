package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/levi/phishmind/config"
	"github.com/levi/phishmind/database"
	"github.com/levi/phishmind/handlers"
	"github.com/levi/phishmind/mailer"
)

func main() {
	// Загружаем конфигурацию
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Println("Using default configuration")
		cfg = config.DefaultConfig()
	}

	// Подключаемся к базе данных
	db, err := database.New(cfg.Database.Path)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Создаем mailer
	m := mailer.New(&cfg.SMTP)

	// Создаем handler
	baseURL := fmt.Sprintf("http://%s:%s", cfg.Server.Host, cfg.Server.Port)
	h := handlers.New(db, m, baseURL)

	// Настраиваем роутер
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()

	// Campaigns
	api.HandleFunc("/campaigns", h.GetCampaigns).Methods("GET")
	api.HandleFunc("/campaigns", h.CreateCampaign).Methods("POST")
	api.HandleFunc("/campaigns/{id}", h.GetCampaign).Methods("GET")
	api.HandleFunc("/campaigns/{id}/launch", h.LaunchCampaign).Methods("POST")
	api.HandleFunc("/campaigns/{id}/targets", h.GetTargets).Methods("GET")
	api.HandleFunc("/campaigns/{id}/results", h.GetResults).Methods("GET")
	api.HandleFunc("/campaigns/{id}/stats", h.GetStats).Methods("GET")

	// Templates
	api.HandleFunc("/templates", h.GetTemplates).Methods("GET")
	api.HandleFunc("/templates", h.CreateTemplate).Methods("POST")
	api.HandleFunc("/templates/{id}", h.GetTemplate).Methods("GET")

	// Targets
	api.HandleFunc("/targets", h.CreateTarget).Methods("POST")

	// Tracking routes
	r.HandleFunc("/track/open", h.TrackOpen).Methods("GET")
	r.HandleFunc("/p/{id}", h.PhishingPage).Methods("GET")
	r.HandleFunc("/p/{id}/submit", h.SubmitCredentials).Methods("POST")

	// Static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	// Web interface
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./web")))

	// Запускаем сервер
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("PhishMind starting on %s", addr)
	log.Printf("Admin credentials: %s / %s", cfg.Admin.Username, cfg.Admin.Password)
	log.Fatal(http.ListenAndServe(addr, r))
}
