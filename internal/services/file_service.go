package services

import (
	"context"
	"mime/multipart"

	"github.com/google/uuid"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/repository"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/storage"
)

type FileService struct {
	store storage.Store
	repo  *repository.FileRepository
}

func NewFileService(store storage.Store, repo *repository.FileRepository) *FileService {
	return &FileService{store: store, repo: repo}
}

func (s *FileService) Upload(ctx context.Context, ownerType string, ownerID uuid.UUID, fileHeader *multipart.FileHeader) (models.UploadedFile, error) {
	object, err := s.store.Save(ctx, ownerType, ownerID, fileHeader)
	if err != nil {
		return models.UploadedFile{}, err
	}
	publicURL := object.PublicURL
	bucket := object.Bucket
	return s.repo.CreateUploadedFile(ctx, models.UploadedFile{
		OwnerID:       ownerID,
		StorageDriver: s.store.Driver(),
		Bucket:        stringPtr(bucket),
		ObjectKey:     object.Key,
		OriginalName:  fileHeader.Filename,
		ContentType:   object.ContentType,
		SizeBytes:     object.SizeBytes,
		PublicURL:     &publicURL,
	})
}

func stringPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
