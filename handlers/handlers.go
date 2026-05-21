package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/levi/phishmind/database"
	"github.com/levi/phishmind/mailer"
	"github.com/levi/phishmind/models"
)

type Handler struct {
	db     *database.DB
	mailer *mailer.Mailer
	baseURL string
}

func New(db *database.DB, m *mailer.Mailer, baseURL string) *Handler {
	return &Handler{
		db:     db,
		mailer: m,
		baseURL: baseURL,
	}
}

// API Handlers

func (h *Handler) GetCampaigns(w http.ResponseWriter, r *http.Request) {
	campaigns, err := h.db.GetCampaigns()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(campaigns)
}

func (h *Handler) CreateCampaign(w http.ResponseWriter, r *http.Request) {
	var campaign models.Campaign
	if err := json.NewDecoder(r.Body).Decode(&campaign); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	campaign.Status = "draft"
	if err := h.db.CreateCampaign(&campaign); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(campaign)
}

func (h *Handler) GetCampaign(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid campaign ID", http.StatusBadRequest)
		return
	}

	campaign, err := h.db.GetCampaign(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(campaign)
}

func (h *Handler) LaunchCampaign(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid campaign ID", http.StatusBadRequest)
		return
	}

	campaign, err := h.db.GetCampaign(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	// Получаем шаблон
	template, err := h.db.GetTemplate(campaign.TemplateID)
	if err != nil {
		http.Error(w, "Template not found", http.StatusNotFound)
		return
	}

	// Получаем цели
	targets, err := h.db.GetTargets(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if len(targets) == 0 {
		http.Error(w, "No targets found", http.StatusBadRequest)
		return
	}

	// Обновляем статус кампании
	if err := h.db.UpdateCampaignStatus(id, "running"); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Отправляем письма в фоне
	go func() {
		for _, target := range targets {
			// Создаем результат
			result := &models.Result{
				CampaignID: campaign.ID,
				TargetID:   target.ID,
				Email:      target.Email,
			}
			if err := h.db.CreateResult(result); err != nil {
				continue
			}

			// Генерируем tracking URL
			trackingURL := fmt.Sprintf("%s/p/%d", h.baseURL, target.ID)

			// Отправляем письмо
			if err := h.mailer.SendPhishingEmail(&target, template, trackingURL); err != nil {
				continue
			}

			// Обновляем результат
			now := time.Now()
			result.Sent = true
			result.SentAt = &now
			h.db.UpdateResult(result)
		}

		// Обновляем статус кампании
		h.db.UpdateCampaignStatus(id, "completed")
	}()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "launched"})
}

func (h *Handler) GetTemplates(w http.ResponseWriter, r *http.Request) {
	templates, err := h.db.GetTemplates()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(templates)
}

func (h *Handler) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	var template models.Template
	if err := json.NewDecoder(r.Body).Decode(&template); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.db.CreateTemplate(&template); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(template)
}

func (h *Handler) GetTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid template ID", http.StatusBadRequest)
		return
	}

	template, err := h.db.GetTemplate(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(template)
}

func (h *Handler) CreateTarget(w http.ResponseWriter, r *http.Request) {
	var target models.Target
	if err := json.NewDecoder(r.Body).Decode(&target); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.db.CreateTarget(&target); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(target)
}

func (h *Handler) GetTargets(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	campaignID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid campaign ID", http.StatusBadRequest)
		return
	}

	targets, err := h.db.GetTargets(campaignID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(targets)
}

func (h *Handler) GetResults(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	campaignID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid campaign ID", http.StatusBadRequest)
		return
	}

	results, err := h.db.GetResults(campaignID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	campaignID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid campaign ID", http.StatusBadRequest)
		return
	}

	stats, err := h.db.GetStats(campaignID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// Tracking Handlers

func (h *Handler) TrackOpen(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	targetID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	result, err := h.db.GetResultByTargetID(targetID)
	if err != nil {
		http.Error(w, "Result not found", http.StatusNotFound)
		return
	}

	if !result.Opened {
		now := time.Now()
		result.Opened = true
		result.OpenedAt = &now
		h.db.UpdateResult(result)
	}

	// Возвращаем прозрачный 1x1 пиксель
	w.Header().Set("Content-Type", "image/gif")
	w.Write([]byte{0x47, 0x49, 0x46, 0x38, 0x39, 0x61, 0x01, 0x00, 0x01, 0x00, 0x80, 0x00, 0x00, 0xFF, 0xFF, 0xFF, 0x00, 0x00, 0x00, 0x21, 0xF9, 0x04, 0x01, 0x00, 0x00, 0x00, 0x00, 0x2C, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x02, 0x02, 0x44, 0x01, 0x00, 0x3B})
}

func (h *Handler) PhishingPage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	targetID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	result, err := h.db.GetResultByTargetID(targetID)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	// Отмечаем клик
	if !result.Clicked {
		now := time.Now()
		result.Clicked = true
		result.ClickedAt = &now
		result.IP = r.RemoteAddr
		result.UserAgent = r.UserAgent()
		h.db.UpdateResult(result)
	}

	// Получаем кампанию и шаблон
	campaign, err := h.db.GetCampaign(result.CampaignID)
	if err != nil {
		http.Error(w, "Campaign not found", http.StatusNotFound)
		return
	}

	template, err := h.db.GetTemplate(campaign.TemplateID)
	if err != nil {
		http.Error(w, "Template not found", http.StatusNotFound)
		return
	}

	// Отображаем фишинговую страницу
	// Заменяем {{TARGET_ID}} на реальный ID
	pageHTML := strings.ReplaceAll(template.PageHTML, "{{TARGET_ID}}", strconv.Itoa(targetID))
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(pageHTML))
}

func (h *Handler) SubmitCredentials(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	targetID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	result, err := h.db.GetResultByTargetID(targetID)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	// Парсим данные формы
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	// Сохраняем отправленные данные
	data, _ := json.Marshal(r.Form)
	now := time.Now()
	result.Submitted = true
	result.SubmittedAt = &now
	result.Data = string(data)
	h.db.UpdateResult(result)

	// Редирект на настоящий сайт или страницу благодарности
	http.Redirect(w, r, "https://www.google.com", http.StatusFound)
}
