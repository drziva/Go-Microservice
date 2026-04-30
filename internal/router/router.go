package router

import (
	"log"
	"microservice/internal/config"
	"microservice/internal/handler"
	"microservice/internal/service"
	"os"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	resendApiKey := os.Getenv("RESEND_API_KEY")
	if resendApiKey == "" {
		log.Fatal("Resend API Key not defined")
	}

	emailClient := config.NewResendClient(resendApiKey)
	emailService := service.NewEmailService(emailClient)
	emailHandler := handler.NewEmailHandler(emailService)

	api := r.Group("/api")

	api.GET("/email", emailHandler.SendBasicEmail)
	api.POST("/email/verification", emailHandler.SendVerificationEmail)

	return r
}
