package models

import "time"

// Campaign представляет фишинговую кампанию
type Campaign struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	TemplateID  int       `json:"template_id"`
	Status      string    `json:"status"` // draft, running, completed
	CreatedAt   time.Time `json:"created_at"`
	LaunchedAt  *time.Time `json:"launched_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// Template представляет шаблон фишинговой страницы
type Template struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Subject     string    `json:"subject"`
	HTMLContent string    `json:"html_content"`
	PageHTML    string    `json:"page_html"`
	CreatedAt   time.Time `json:"created_at"`
}

// Target представляет цель (получателя)
type Target struct {
	ID         int       `json:"id"`
	CampaignID int       `json:"campaign_id"`
	Email      string    `json:"email"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	Position   string    `json:"position"`
	CreatedAt  time.Time `json:"created_at"`
}

// Result представляет результат взаимодействия цели с кампанией
type Result struct {
	ID         int        `json:"id"`
	CampaignID int        `json:"campaign_id"`
	TargetID   int        `json:"target_id"`
	Email      string     `json:"email"`
	Sent       bool       `json:"sent"`
	SentAt     *time.Time `json:"sent_at,omitempty"`
	Opened     bool       `json:"opened"`
	OpenedAt   *time.Time `json:"opened_at,omitempty"`
	Clicked    bool       `json:"clicked"`
	ClickedAt  *time.Time `json:"clicked_at,omitempty"`
	Submitted  bool       `json:"submitted"`
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
	Data       string     `json:"data,omitempty"` // JSON с отправленными данными
	IP         string     `json:"ip,omitempty"`
	UserAgent  string     `json:"user_agent,omitempty"`
}

// Stats представляет статистику кампании
type Stats struct {
	Total     int `json:"total"`
	Sent      int `json:"sent"`
	Opened    int `json:"opened"`
	Clicked   int `json:"clicked"`
	Submitted int `json:"submitted"`
}
