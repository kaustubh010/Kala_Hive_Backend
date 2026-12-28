package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
)

type FileRepository struct {
	db *pgxpool.Pool
}

func NewFileRepository(db *pgxpool.Pool) *FileRepository {
	return &FileRepository{db: db}
}

func (r *FileRepository) CreateUploadedFile(ctx context.Context, file models.UploadedFile) (models.UploadedFile, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO uploaded_files (owner_id, storage_key, file_url, file_name, mime_type, file_size)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`, file.OwnerID, file.ObjectKey, file.PublicURL, file.OriginalName, file.ContentType, file.SizeBytes).Scan(&file.ID, &file.CreatedAt)
	return file, err
}
