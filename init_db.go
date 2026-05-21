package main

import (
	"log"
	"os"

	"github.com/levi/phishmind/database"
	"github.com/levi/phishmind/models"
)

func main() {
	// Удаляем старую базу данных если есть
	os.Remove("phishmind.db")

	// Создаем новую базу данных
	db, err := database.New("phishmind.db")
	if err != nil {
		log.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	log.Println("Database created successfully")

	// Читаем шаблоны
	templates := []struct {
		name     string
		subject  string
		filename string
	}{
		{
			name:     "Microsoft Login",
			subject:  "Microsoft Account Security Alert",
			filename: "templates/microsoft.html",
		},
		{
			name:     "Facebook Login",
			subject:  "Facebook Security Check Required",
			filename: "templates/facebook.html",
		},
		{
			name:     "GitHub Login",
			subject:  "GitHub Security Verification",
			filename: "templates/github.html",
		},
		{
			name:     "Instagram Login",
			subject:  "Instagram Login Attempt",
			filename: "templates/instagram.html",
		},
		{
			name:     "Google Login",
			subject:  "Google Account Sign-in Attempt",
			filename: "templates/google.html",
		},
	}

	// Добавляем шаблоны в базу данных
	for _, tmpl := range templates {
		// Читаем HTML файл
		pageHTML, err := os.ReadFile(tmpl.filename)
		if err != nil {
			log.Printf("Failed to read template %s: %v", tmpl.filename, err)
			continue
		}

		// Email HTML (простой шаблон)
		emailHTML := `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2>Security Alert</h2>
        <p>Hello {{.FirstName}},</p>
        <p>We detected an unusual sign-in attempt to your account. If this was you, please verify your identity by clicking the link below:</p>
        <p style="margin: 30px 0;">
            <a href="{{.URL}}" style="background: #0067b8; color: white; padding: 12px 30px; text-decoration: none; border-radius: 4px; display: inline-block;">
                Verify Identity
            </a>
        </p>
        <p>If you did not attempt to sign in, please secure your account immediately.</p>
        <p>Thank you,<br>Security Team</p>
    </div>
</body>
</html>
`

		template := &models.Template{
			Name:        tmpl.name,
			Subject:     tmpl.subject,
			HTMLContent: emailHTML,
			PageHTML:    string(pageHTML),
		}

		if err := db.CreateTemplate(template); err != nil {
			log.Printf("Failed to create template %s: %v", tmpl.name, err)
			continue
		}

		log.Printf("Created template: %s", tmpl.name)
	}

	log.Println("Database initialization completed!")
}
