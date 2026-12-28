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
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}

		header, err := ctx.FormFile("file")
		if err != nil {
			response.Error(ctx, response.BadRequest("multipart form field 'file' is required: "+err.Error()))
			return
		}

		uploaded, err := h.files.Upload(
			ctx.Request.Context(),
			subject.Role,
			subject.ID,
			header,
		)
		if err != nil {
			response.Error(ctx, err)
			return
		}

		response.JSON(ctx, http.StatusCreated, "file uploaded", uploaded)
	}
}
