package catalog

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/handler"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/repository"
)

type CatalogModule struct {
	Handler    *handler.CatalogHandler
	Repository *repository.CatalogRepository
}

// Initialize wires up the dependencies for catalog module
func Initialize(db *pgxpool.Pool) *CatalogModule {
	repo := repository.NewCatalogRepository(db)
	h := handler.NewCatalogHandler(repo)

	return &CatalogModule{
		Handler:    h,
		Repository: repo,
	}
}

// SetupRoutes registers routes for catalog module
func (m *CatalogModule) SetupRoutes(router *gin.RouterGroup) {
	// Public routes (no auth required for catalog)
	instansi := router.Group("/instansi")
	{
		instansi.GET("", m.Handler.ListInstansi)
		instansi.GET("/:id", m.Handler.GetInstansiByID)
		instansi.GET("/:id/layanan", m.Handler.ListLayananByInstansi)
	}
}
