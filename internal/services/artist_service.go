package services

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type ArtistService struct {
	pool *pgxpool.Pool
}

func NewArtistService(pool *pgxpool.Pool) *ArtistService {
	return &ArtistService{
		pool: pool,
	}
}