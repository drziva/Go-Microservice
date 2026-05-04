package service

import (
	"errors"
	"log"
	"microservice/internal/dto"
	templates "microservice/internal/html"

	"github.com/resend/resend-go/v2"
)

type EmailService struct {
	emailClient *resend.Client
}

func NewEmailService(emailClient *resend.Client) *EmailService {
	return &EmailService{emailClient}
}

func (s *EmailService) SendBasicEmail() error {
	params := &resend.SendEmailRequest{
		From:    "onboarding@resend.dev",
		To:      []string{"nikolazivaljevic15@gmail.com"},
		Subject: "Go MicroEmail",
		Html:    "<p>HELLO FROM GO!</p>",
	}

	sent, err := s.emailClient.Emails.Send(params)
	if err != nil {
		return err
	}

	log.Print("EMAIL SUCCESSFULLY SENT: ", sent)
	return nil
}

func (s *EmailService) SendVerificationEmail(emailRequest dto.EmailRequest) (string, error) {
	var emailBody string
	var emailTitle string
	switch emailRequest.RequestType {
	case dto.ConfirmEmail:
		emailBody = templates.GenerateVerifyEmailHTML(emailRequest.Code)
		emailTitle = "Verify Email"
	case dto.LinkAccount:
		emailBody = templates.GenerateLinkAccountHTML(emailRequest.Code)
		emailTitle = "Link Account"
	case dto.ResetPassword:
		emailBody = templates.GenerateResetPasswordHTML(emailRequest.Code)
		emailTitle = "Reset Password"
	default:
		return "", errors.New("invalid request type")
	}

	params := &resend.SendEmailRequest{
		From:    "onboarding@resend.dev",
		To:      []string{emailRequest.Email},
		Subject: emailTitle,
		Html:    emailBody,
	}

	sent, err := s.emailClient.Emails.Send(params)
	if err != nil {
		return "", err
	}

	log.Print("VERIFICATION EMAIL SUCCESSFULLY SENT: ", sent)
	return "verification email successfully sent", nil
}
