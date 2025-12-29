package httpserver

import "github.com/gin-gonic/gin"

func NewRouter(h *Handlers, fb *FirebaseHandlers) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	api := r.Group("/api")
	{
		api.GET("/health", h.Health)
		api.POST("/sms/send", h.SendSMS)

		// Firebase verify: ลง route เฉพาะตอนมี fb handlers
		if fb != nil {
			api.POST("/auth/firebase/verify", fb.Verify)
		}
	}

	return r
}
