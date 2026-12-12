package main

import (
	"errors"
	"fmt"
	"net/smtp"
	"os"
	"strings"
)

func sendInvitationEmail(to string, link string) error {
	host := os.Getenv("FAMILYPLACE_SMTP_HOST")
	port := os.Getenv("FAMILYPLACE_SMTP_PORT")
	username := os.Getenv("FAMILYPLACE_SMTP_USERNAME")
	password := os.Getenv("FAMILYPLACE_SMTP_PASSWORD")
	from := os.Getenv("FAMILYPLACE_SMTP_FROM")
	if host == "" || port == "" || from == "" {
		return errors.New("SMTP is not configured")
	}

	message := strings.Join([]string{
		"To: " + to,
		"From: " + from,
		"Subject: FamilyPlace invitation",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		"You have been invited to FamilyPlace.",
		"",
		"Create your account:",
		link,
		"",
		"This invitation expires in 7 days.",
		"",
	}, "\r\n")

	var auth smtp.Auth
	if username != "" {
		auth = smtp.PlainAuth("", username, password, host)
	}
	if err := smtp.SendMail(host+":"+port, auth, from, []string{to}, []byte(message)); err != nil {
		return fmt.Errorf("send invitation email: %w", err)
	}
	return nil
}
