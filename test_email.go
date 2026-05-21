package main

import (
	"fmt"
	"log"

	"gopkg.in/gomail.v2"
)

func main() {
	m := gomail.NewMessage()
	m.SetHeader("From", "seanseak83@gmail.com")
	m.SetHeader("To", "seanseak83@gmail.com")
	m.SetHeader("Subject", "PhishMind Test Email")
	m.SetBody("text/html", `
		<h2>Test Email from PhishMind</h2>
		<p>If you received this, SMTP is working correctly!</p>
		<p>Time: 2026-05-21 18:44</p>
	`)

	d := gomail.NewDialer("smtp.gmail.com", 587, "seanseak83@gmail.com", "jfpd etkv nuqw wftb")

	if err := d.DialAndSend(m); err != nil {
		log.Fatalf("Failed to send email: %v", err)
	}

	fmt.Println("✅ Email sent successfully!")
}
