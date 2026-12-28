package storage

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
)

type StoredObject struct {
	Key         string
	Bucket      string
	PublicURL   string
	ContentType string
	SizeBytes   int64
}

type Store interface {
	Driver() string
	Save(ctx context.Context, ownerType string, ownerID uuid.UUID, fileHeader *multipart.FileHeader) (StoredObject, error)
	GetURL(ctx context.Context, bucket, objectKey string) (string, error)
}

type LocalStore struct {
	rootDir    string
	publicBase string
	maxBytes   int64
}

func NewLocalStore(rootDir, publicBase string, maxBytes int64) *LocalStore {
	return &LocalStore{rootDir: rootDir, publicBase: strings.TrimRight(publicBase, "/"), maxBytes: maxBytes}
}

func (s *LocalStore) Driver() string {
	return "local"
}

func (s *LocalStore) Save(ctx context.Context, ownerType string, ownerID uuid.UUID, fileHeader *multipart.FileHeader) (StoredObject, error) {
	if fileHeader.Size == 0 {
		return StoredObject{}, response.BadRequest("uploaded file is empty")
	}
	if fileHeader.Size > s.maxBytes {
		return StoredObject{}, response.PayloadTooLarge(
			fmt.Sprintf("file too large (%d bytes): maximum allowed size is %d bytes (%.1f MB)", fileHeader.Size, s.maxBytes, float64(s.maxBytes)/(1024*1024)),
		)
	}
	src, err := fileHeader.Open()
	if err != nil {
		return StoredObject{}, response.BadRequest("failed to open uploaded file: " + err.Error())
	}
	defer src.Close()

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	key := filepath.Join(ownerType, uuid.NewString()+ext)
	if ownerID != uuid.Nil {
		key = filepath.Join(ownerType, ownerID.String(), uuid.NewString()+ext)
	}
	path := filepath.Join(s.rootDir, key)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return StoredObject{}, response.InternalError("failed to create upload directory: " + err.Error())
	}
	dst, err := os.Create(path)
	if err != nil {
		return StoredObject{}, response.InternalError("failed to create file on disk: " + err.Error())
	}
	defer dst.Close()

	written, err := io.Copy(dst, io.LimitReader(src, s.maxBytes+1))
	if err != nil {
		_ = os.Remove(path)
		return StoredObject{}, response.InternalError("failed to write uploaded file: " + err.Error())
	}
	if written == 0 {
		_ = os.Remove(path)
		return StoredObject{}, response.BadRequest("uploaded file is empty")
	}
	if written > s.maxBytes {
		_ = os.Remove(path)
		return StoredObject{}, response.PayloadTooLarge(
			fmt.Sprintf("file too large: maximum allowed size is %d bytes (%.1f MB)", s.maxBytes, float64(s.maxBytes)/(1024*1024)),
		)
	}

	contentType := fileHeader.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return StoredObject{
		Key:         filepath.ToSlash(key),
		PublicURL:   s.publicBase + "/uploads/" + filepath.ToSlash(key),
		ContentType: contentType,
		SizeBytes:   written,
	}, nil
}

func (s *LocalStore) GetURL(ctx context.Context, bucket, objectKey string) (string, error) {
	if objectKey == "" {
		return "", response.BadRequest("object key is required")
	}
	objectKey = strings.TrimLeft(filepath.ToSlash(objectKey), "/")
	return s.publicBase + "/uploads/" + objectKey, nil
}
