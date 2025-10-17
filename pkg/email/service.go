package email

import (
	"fmt"
	"os"

	"gopkg.in/gomail.v2"
)

func SendEmail(email string) (bool, string) {
	host := "smtp.gmail.com"
	port := 587
	user := os.Getenv("SMTP_USER")
	password := os.Getenv("SMTP_PASS")

	if user == "" || password == "" {
		fmt.Printf("[CONFIG ERROR] SMTP credentials (SMTP_USER/SMTP_PASS) are not set. Skipping email to %s.\n", email)
		return false, "Fail: No credentials defined." // Falha imediata se não houver credencial
	}

	msg := gomail.NewMessage()
	msg.SetHeader("From", user)
	msg.SetHeader("To", email)
	msg.SetHeader("Subject", "Gomail")
	msg.SetBody("text/plain", "Hello, this is Gomail working with API!")

	dialer := gomail.NewDialer(host, port, user, password)
	if err := dialer.DialAndSend(msg); err != nil {
		fmt.Printf("[ERROR] Failed to send email to %s: %v\n", email, err)
		return false, fmt.Sprintf("SMTP Error: %v", err)
	}

	fmt.Printf("E-mail sent with success: %s", email)
	return true, ""
}
