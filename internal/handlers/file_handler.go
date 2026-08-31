package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/services"
)

type FileHandler struct {
	files *services.FileService
}

func NewFileHandler(files *services.FileService) *FileHandler {
	return &FileHandler{
		files: files,
	}
}

func (h *FileHandler) Upload() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Get authenticated user.
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}

		// Get uploaded file.
		header, err := ctx.FormFile("file")
		if err != nil {
			response.Error(ctx, response.BadRequest("file is required"))
			return
		}

		// Upload the file.
		uploaded, err := h.files.Upload(
			ctx.Request.Context(),
			subject.Role,
			subject.ID,
			header,
		)
		if err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}

		response.JSON(
			ctx,
			http.StatusCreated,
			"file uploaded",
			uploaded,
		)
	}
}
