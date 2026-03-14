package controllers

import (
	"server/api/services"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	AuthService *services.AuthService
}

func (h *AuthController) GoogleLogin(c *gin.Context) {
	var body struct {
		IDToken string `json:"id_token"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	// Logic to verify token and get JWT...
	token, err := h.AuthService.AuthenticateGoogle(c.Request.Context(), body.IDToken)
	if err != nil {
		c.JSON(401, gin.H{"error": "Authentication failed"})
		return
	}

	c.JSON(200, gin.H{"token": token})
}
