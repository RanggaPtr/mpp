package booking

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/booking/handler"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/booking/repository"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/booking/service"
	catalogRepo "github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/repository"
)

type BookingModule struct {
	Handler    *handler.BookingHandler
	Service    *service.BookingService
	Repository *repository.BookingRepository
}

// Initialize wires up the dependencies for booking module
func Initialize(db *pgxpool.Pool) *BookingModule {
	bookingRepo := repository.NewBookingRepository(db)
	kuotaRepo := repository.NewKuotaRepository(db)
	pemohonRepo := repository.NewPemohonRepository(db)
	catRepo := catalogRepo.NewCatalogRepository(db)

	svc := service.NewBookingService(bookingRepo, kuotaRepo, pemohonRepo, catRepo)
	h := handler.NewBookingHandler(svc)

	return &BookingModule{
		Handler:    h,
		Service:    svc,
		Repository: bookingRepo,
	}
}

// SetupRoutes registers routes for booking module
func (m *BookingModule) SetupRoutes(router *gin.RouterGroup) {
	// Public routes
	availability := router.Group("/availability")
	{
		availability.GET("", m.Handler.CheckAvailability)
	}

	booking := router.Group("/booking")
	{
		booking.POST("", m.Handler.CreateBooking)
		booking.GET("/:id", m.Handler.GetBooking)
		booking.POST("/:id/cancel", m.Handler.CancelBooking)
		booking.POST("/:id/qr", m.Handler.GenerateQRToken)
	}

	kiosk := router.Group("/kiosk")
	{
		kiosk.POST("/checkin", m.Handler.CheckIn)
	}
}
