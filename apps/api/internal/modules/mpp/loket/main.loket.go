package loket

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	antrianRepo "github.com/ndollem/mpp/apps/api/internal/modules/mpp/antrian/repository"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/handler"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/repository"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/service"
)

type LoketModule struct {
	Handler    *handler.LoketHandler
	Service    *service.LoketService
	Repository *repository.LoketRepository
}

// Initialize wires up the dependencies for loket module
func Initialize(db *pgxpool.Pool) *LoketModule {
	loketRepo := repository.NewLoketRepository(db)
	antRepo := antrianRepo.NewAntrianRepository(db)

	svc := service.NewLoketService(loketRepo, antRepo)
	h := handler.NewLoketHandler(svc)

	return &LoketModule{
		Handler:    h,
		Service:    svc,
		Repository: loketRepo,
	}
}

// SetupRoutes registers routes for loket module
func (m *LoketModule) SetupRoutes(router *gin.RouterGroup) {
	loket := router.Group("/loket")
	{
		loket.GET("/active-calls", m.Handler.GetActiveCalls)
		loket.POST("/call", m.Handler.CallNext)
		loket.POST("/finish", m.Handler.Finish)
	}
}
