package database

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/levi/phishmind/models"
)

type DB struct {
	conn *sql.DB
}

// New создает новое подключение к базе данных
func New(path string) (*DB, error) {
	conn, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}

	db := &DB{conn: conn}
	if err := db.createTables(); err != nil {
		return nil, err
	}

	return db, nil
}

// createTables создает таблицы в базе данных
func (db *DB) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS campaigns (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		template_id INTEGER,
		status TEXT DEFAULT 'draft',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		launched_at DATETIME,
		completed_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS templates (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		subject TEXT NOT NULL,
		html_content TEXT NOT NULL,
		page_html TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS targets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		campaign_id INTEGER NOT NULL,
		email TEXT NOT NULL,
		first_name TEXT,
		last_name TEXT,
		position TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (campaign_id) REFERENCES campaigns(id)
	);

	CREATE TABLE IF NOT EXISTS results (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		campaign_id INTEGER NOT NULL,
		target_id INTEGER NOT NULL,
		email TEXT NOT NULL,
		sent BOOLEAN DEFAULT 0,
		sent_at DATETIME,
		opened BOOLEAN DEFAULT 0,
		opened_at DATETIME,
		clicked BOOLEAN DEFAULT 0,
		clicked_at DATETIME,
		submitted BOOLEAN DEFAULT 0,
		submitted_at DATETIME,
		data TEXT,
		ip TEXT,
		user_agent TEXT,
		FOREIGN KEY (campaign_id) REFERENCES campaigns(id),
		FOREIGN KEY (target_id) REFERENCES targets(id)
	);
	`

	_, err := db.conn.Exec(schema)
	return err
}

// Close закрывает соединение с базой данных
func (db *DB) Close() error {
	return db.conn.Close()
}

// CreateCampaign создает новую кампанию
func (db *DB) CreateCampaign(campaign *models.Campaign) error {
	result, err := db.conn.Exec(
		"INSERT INTO campaigns (name, template_id, status, created_at) VALUES (?, ?, ?, ?)",
		campaign.Name, campaign.TemplateID, campaign.Status, time.Now(),
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	campaign.ID = int(id)
	return nil
}

// GetCampaigns возвращает все кампании
func (db *DB) GetCampaigns() ([]models.Campaign, error) {
	rows, err := db.conn.Query("SELECT id, name, template_id, status, created_at, launched_at, completed_at FROM campaigns ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var campaigns []models.Campaign
	for rows.Next() {
		var c models.Campaign
		err := rows.Scan(&c.ID, &c.Name, &c.TemplateID, &c.Status, &c.CreatedAt, &c.LaunchedAt, &c.CompletedAt)
		if err != nil {
			return nil, err
		}
		campaigns = append(campaigns, c)
	}

	return campaigns, nil
}

// GetCampaign возвращает кампанию по ID
func (db *DB) GetCampaign(id int) (*models.Campaign, error) {
	var c models.Campaign
	err := db.conn.QueryRow(
		"SELECT id, name, template_id, status, created_at, launched_at, completed_at FROM campaigns WHERE id = ?",
		id,
	).Scan(&c.ID, &c.Name, &c.TemplateID, &c.Status, &c.CreatedAt, &c.LaunchedAt, &c.CompletedAt)

	if err != nil {
		return nil, err
	}
	return &c, nil
}

// UpdateCampaignStatus обновляет статус кампании
func (db *DB) UpdateCampaignStatus(id int, status string) error {
	_, err := db.conn.Exec("UPDATE campaigns SET status = ? WHERE id = ?", status, id)
	return err
}

// CreateTemplate создает новый шаблон
func (db *DB) CreateTemplate(template *models.Template) error {
	result, err := db.conn.Exec(
		"INSERT INTO templates (name, subject, html_content, page_html, created_at) VALUES (?, ?, ?, ?, ?)",
		template.Name, template.Subject, template.HTMLContent, template.PageHTML, time.Now(),
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	template.ID = int(id)
	return nil
}

// GetTemplates возвращает все шаблоны
func (db *DB) GetTemplates() ([]models.Template, error) {
	rows, err := db.conn.Query("SELECT id, name, subject, html_content, page_html, created_at FROM templates ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []models.Template
	for rows.Next() {
		var t models.Template
		err := rows.Scan(&t.ID, &t.Name, &t.Subject, &t.HTMLContent, &t.PageHTML, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		templates = append(templates, t)
	}

	return templates, nil
}

// GetTemplate возвращает шаблон по ID
func (db *DB) GetTemplate(id int) (*models.Template, error) {
	var t models.Template
	err := db.conn.QueryRow(
		"SELECT id, name, subject, html_content, page_html, created_at FROM templates WHERE id = ?",
		id,
	).Scan(&t.ID, &t.Name, &t.Subject, &t.HTMLContent, &t.PageHTML, &t.CreatedAt)

	if err != nil {
		return nil, err
	}
	return &t, nil
}

// CreateTarget создает новую цель
func (db *DB) CreateTarget(target *models.Target) error {
	result, err := db.conn.Exec(
		"INSERT INTO targets (campaign_id, email, first_name, last_name, position, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		target.CampaignID, target.Email, target.FirstName, target.LastName, target.Position, time.Now(),
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	target.ID = int(id)
	return nil
}

// GetTargets возвращает все цели для кампании
func (db *DB) GetTargets(campaignID int) ([]models.Target, error) {
	rows, err := db.conn.Query(
		"SELECT id, campaign_id, email, first_name, last_name, position, created_at FROM targets WHERE campaign_id = ?",
		campaignID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []models.Target
	for rows.Next() {
		var t models.Target
		err := rows.Scan(&t.ID, &t.CampaignID, &t.Email, &t.FirstName, &t.LastName, &t.Position, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		targets = append(targets, t)
	}

	return targets, nil
}

// CreateResult создает новый результат
func (db *DB) CreateResult(result *models.Result) error {
	res, err := db.conn.Exec(
		"INSERT INTO results (campaign_id, target_id, email) VALUES (?, ?, ?)",
		result.CampaignID, result.TargetID, result.Email,
	)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}

	result.ID = int(id)
	return nil
}

// UpdateResult обновляет результат
func (db *DB) UpdateResult(result *models.Result) error {
	_, err := db.conn.Exec(`
		UPDATE results SET
			sent = ?, sent_at = ?,
			opened = ?, opened_at = ?,
			clicked = ?, clicked_at = ?,
			submitted = ?, submitted_at = ?,
			data = ?, ip = ?, user_agent = ?
		WHERE id = ?`,
		result.Sent, result.SentAt,
		result.Opened, result.OpenedAt,
		result.Clicked, result.ClickedAt,
		result.Submitted, result.SubmittedAt,
		result.Data, result.IP, result.UserAgent,
		result.ID,
	)
	return err
}

// GetResults возвращает все результаты для кампании
func (db *DB) GetResults(campaignID int) ([]models.Result, error) {
	rows, err := db.conn.Query(`
		SELECT id, campaign_id, target_id, email,
			sent, sent_at, opened, opened_at,
			clicked, clicked_at, submitted, submitted_at,
			data, ip, user_agent
		FROM results WHERE campaign_id = ?`,
		campaignID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.Result
	for rows.Next() {
		var r models.Result
		var data, ip, userAgent sql.NullString
		err := rows.Scan(
			&r.ID, &r.CampaignID, &r.TargetID, &r.Email,
			&r.Sent, &r.SentAt, &r.Opened, &r.OpenedAt,
			&r.Clicked, &r.ClickedAt, &r.Submitted, &r.SubmittedAt,
			&data, &ip, &userAgent,
		)
		if err != nil {
			return nil, err
		}
		if data.Valid {
			r.Data = data.String
		}
		if ip.Valid {
			r.IP = ip.String
		}
		if userAgent.Valid {
			r.UserAgent = userAgent.String
		}
		results = append(results, r)
	}

	return results, nil
}

// GetResultByTargetID возвращает результат по ID цели
func (db *DB) GetResultByTargetID(targetID int) (*models.Result, error) {
	var r models.Result
	var data, ip, userAgent sql.NullString
	err := db.conn.QueryRow(`
		SELECT id, campaign_id, target_id, email,
			sent, sent_at, opened, opened_at,
			clicked, clicked_at, submitted, submitted_at,
			data, ip, user_agent
		FROM results WHERE target_id = ?`,
		targetID,
	).Scan(
		&r.ID, &r.CampaignID, &r.TargetID, &r.Email,
		&r.Sent, &r.SentAt, &r.Opened, &r.OpenedAt,
		&r.Clicked, &r.ClickedAt, &r.Submitted, &r.SubmittedAt,
		&data, &ip, &userAgent,
	)

	if err != nil {
		return nil, err
	}
	if data.Valid {
		r.Data = data.String
	}
	if ip.Valid {
		r.IP = ip.String
	}
	if userAgent.Valid {
		r.UserAgent = userAgent.String
	}
	return &r, nil
}

// GetStats возвращает статистику кампании
func (db *DB) GetStats(campaignID int) (*models.Stats, error) {
	var stats models.Stats

	err := db.conn.QueryRow(`
		SELECT
			COUNT(*) as total,
			SUM(CASE WHEN sent = 1 THEN 1 ELSE 0 END) as sent,
			SUM(CASE WHEN opened = 1 THEN 1 ELSE 0 END) as opened,
			SUM(CASE WHEN clicked = 1 THEN 1 ELSE 0 END) as clicked,
			SUM(CASE WHEN submitted = 1 THEN 1 ELSE 0 END) as submitted
		FROM results WHERE campaign_id = ?`,
		campaignID,
	).Scan(&stats.Total, &stats.Sent, &stats.Opened, &stats.Clicked, &stats.Submitted)

	if err != nil {
		return nil, err
	}
	return &stats, nil
}
