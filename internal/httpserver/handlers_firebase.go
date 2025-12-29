package httpserver

import (
	"net/http"
	"strings"

	"github.com/ChinawatDc/019-go-api-sms/internal/firebaseauth"
	"github.com/gin-gonic/gin"
)

type FirebaseHandlers struct {
	Admin *firebaseauth.Admin
}

func NewFirebaseHandlers(a *firebaseauth.Admin) *FirebaseHandlers {
	return &FirebaseHandlers{Admin: a}
}

type verifyDTO struct {
	IDToken string `json:"idToken"`
}

func (h *FirebaseHandlers) Verify(c *gin.Context) {
	var dto verifyDTO
	if err := c.ShouldBindJSON(&dto); err != nil || strings.TrimSpace(dto.IDToken) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": "idToken is required"})
		return
	}

	u, err := h.Admin.VerifyIDToken(c.Request.Context(), dto.IDToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"ok": false, "error": err.Error()})
		return
	}

	// ตรงนี้คุณจะ:
	// 1) create session ของระบบคุณเอง หรือ
	// 2) issue JWT ของคุณเอง
	c.JSON(http.StatusOK, gin.H{
		"ok": true,
		"uid": u.UID,
		"phoneNumber": u.PhoneNumber,
	})
}
