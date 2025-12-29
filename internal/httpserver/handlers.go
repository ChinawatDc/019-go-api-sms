package httpserver

import (
	"net/http"
	"strings"

	"github.com/ChinawatDc/019-go-api-sms/internal/sms"
	"github.com/gin-gonic/gin"
)

type Handlers struct {
	SMS sms.Provider
}

func NewHandlers(p sms.Provider) *Handlers {
	return &Handlers{SMS: p}
}

func (h *Handlers) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

type sendSMSDTO struct {
	To      string `json:"to"`
	Message string `json:"message"`
}

func (h *Handlers) SendSMS(c *gin.Context) {
	var dto sendSMSDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": err.Error()})
		return
	}

	dto.To = strings.TrimSpace(dto.To)
	dto.Message = strings.TrimSpace(dto.Message)
	if dto.To == "" || dto.Message == "" {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": "to and message are required"})
		return
	}

	res, err := h.SMS.Send(c.Request.Context(), dto.To, dto.Message)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "result": res})
}
