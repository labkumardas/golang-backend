package middleware

import (
	"time"

	"golang-backend/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Logger() gin.HandlerFunc {

	return func(c *gin.Context) {

		start := time.Now()
		c.Next()

		logger.Log.Info("request",
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
		)
	}
}
