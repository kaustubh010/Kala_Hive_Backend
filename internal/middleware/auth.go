package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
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
			response.Error(ctx, response.Unauthorized("missing bearer token in Authorization header"))
			ctx.Abort()
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if token == "" {
			response.Error(ctx, response.Unauthorized("bearer token is empty"))
			ctx.Abort()
			return
		}

		claims, err := jwtManager.Parse(token)
		if err != nil {
			response.Error(ctx, response.Unauthorized("invalid or expired bearer token: "+err.Error()))
			ctx.Abort()
			return
		}

		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			response.Error(ctx, response.Unauthorized("invalid token subject UUID"))
			ctx.Abort()
			return
		}

		ctx.Set(SubjectKey, Subject{
			ID:   userID,
			Role: claims.Role,
		})
		ctx.Next()
	}
}

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		value, exists := ctx.Get(SubjectKey)
		if !exists {
			response.Error(ctx, response.Unauthorized("authentication required"))
			ctx.Abort()
			return
		}

		subject, ok := value.(Subject)
		if !ok {
			response.Error(ctx, response.Unauthorized("invalid authentication context"))
			ctx.Abort()
			return
		}

		for _, role := range allowedRoles {
			if subject.Role == role {
				ctx.Next()
				return
			}
		}

		response.Error(ctx, response.Forbidden("insufficient permissions: requires role "+strings.Join(allowedRoles, " or ")))
		ctx.Abort()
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
