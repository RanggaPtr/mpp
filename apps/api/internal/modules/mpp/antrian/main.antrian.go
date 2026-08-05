package antrian

import (
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/antrian/repository"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/antrian/service"
	catalogRepo "github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/repository"
)

type AntrianModule struct {
	Service    *service.AntrianService
	Repository *repository.AntrianRepository
}

// Initialize wires up the dependencies for antrian module
func Initialize(db *pgxpool.Pool, redisClient *goredis.Client) *AntrianModule {
	antrianRepo := repository.NewAntrianRepository(db)
	catRepo := catalogRepo.NewCatalogRepository(db)

	svc := service.NewAntrianService(antrianRepo, catRepo, redisClient)

	return &AntrianModule{
		Service:    svc,
		Repository: antrianRepo,
	}
}
