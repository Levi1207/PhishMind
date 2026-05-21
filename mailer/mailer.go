package mailer

import (
	"fmt"
	"strings"

	"gopkg.in/gomail.v2"
	"github.com/levi/phishmind/config"
	"github.com/levi/phishmind/models"
)

type Mailer struct {
	config *config.SMTPConfig
	dialer *gomail.Dialer
}

// New создает новый mailer
func New(cfg *config.SMTPConfig) *Mailer {
	dialer := gomail.NewDialer(cfg.Host, cfg.Port, cfg.Username, cfg.Password)

	return &Mailer{
		config: cfg,
		dialer: dialer,
	}
}

// SendPhishingEmail отправляет фишинговое письмо
func (m *Mailer) SendPhishingEmail(target *models.Target, template *models.Template, trackingURL string) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", m.config.From)
	msg.SetHeader("To", target.Email)
	msg.SetHeader("Subject", template.Subject)

	// Заменяем плейсхолдеры в HTML
	html := template.HTMLContent
	html = strings.ReplaceAll(html, "{{.FirstName}}", target.FirstName)
	html = strings.ReplaceAll(html, "{{.LastName}}", target.LastName)
	html = strings.ReplaceAll(html, "{{.Email}}", target.Email)
	html = strings.ReplaceAll(html, "{{.Position}}", target.Position)
	html = strings.ReplaceAll(html, "{{.URL}}", trackingURL)

	// Добавляем tracking pixel для отслеживания открытий
	trackingPixel := fmt.Sprintf(`<img src="%s/track/open?id=%d" width="1" height="1" style="display:none;" />`,
		trackingURL, target.ID)
	html += trackingPixel

	msg.SetBody("text/html", html)

	// Отправляем письмо
	if err := m.dialer.DialAndSend(msg); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
