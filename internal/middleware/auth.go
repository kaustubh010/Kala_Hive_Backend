package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
)

const (
	SubjectKey = "subject"
)

type Subject struct {
	ID   uuid.UUID
	Role string
}

func RequireAuth(jwtManager *auth.JWTManager) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := ctx.GetHeader("Authorization")

		if !strings.HasPrefix(header, "Bearer ") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "missing bearer token",
			})
			return
		}

		token := strings.TrimSpace(
			strings.TrimPrefix(header, "Bearer "),
		)

		if token == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "missing bearer token",
			})
			return
		}

		claims, err := jwtManager.Parse(token)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "invalid bearer token",
			})
			return
		}

		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "invalid token subject",
			})
			return
		}

		subject := Subject{
			ID:   userID,
			Role: claims.Role,
		}

		ctx.Set(SubjectKey, subject)

		ctx.Next()
	}
}

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		value, exists := ctx.Get(SubjectKey)

		if !exists {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "authentication required",
			})
			return
		}

		subject, ok := value.(Subject)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "invalid authentication context",
			})
			return
		}

		for _, role := range allowedRoles {
			if subject.Role == role {
				ctx.Next()
				return
			}
		}

		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "insufficient permissions",
		})
	}
}

func CurrentSubject(ctx *gin.Context) (Subject, bool) {
	value, exists := ctx.Get(SubjectKey)
	if !exists {
		return Subject{}, false
	}

	subject, ok := value.(Subject)
	return subject, ok
}