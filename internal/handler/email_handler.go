package handler

import (
	"microservice/internal/dto"
	"microservice/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type EmailHandler struct {
	emailService *service.EmailService
}

func NewEmailHandler(emailService *service.EmailService) *EmailHandler {
	return &EmailHandler{
		emailService,
	}
}

func (h *EmailHandler) SendBasicEmail(c *gin.Context) {
	err := h.emailService.SendBasicEmail()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, "email sent successfully")
}

func (h *EmailHandler) SendVerificationEmail(c *gin.Context) {
	var emailRequest dto.EmailRequest

	if err := c.ShouldBindJSON(&emailRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	msg, err := h.emailService.SendVerificationEmail(emailRequest)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": msg})
}
