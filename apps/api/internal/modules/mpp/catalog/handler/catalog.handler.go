package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/domain"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/dto"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/repository"
	"github.com/ndollem/mpp/apps/api/internal/shared/response"
)

type CatalogHandler struct {
	repo *repository.CatalogRepository
}

func NewCatalogHandler(repo *repository.CatalogRepository) *CatalogHandler {
	return &CatalogHandler{repo: repo}
}

// ListInstansi handles GET /mpp/v1/instansi
func (h *CatalogHandler) ListInstansi(c *gin.Context) {
	// For public endpoints, we default to the first company if not provided via query
	// Ideally, this should come from context/auth if they are logged in, or a config
	companyID := c.Query("company_id")
	if companyID == "" {
		// Use the demo seeded company ID
		companyID = "a1000000-0000-0000-0000-000000000001" 
	}

	instansis, err := h.repo.ListInstansi(c.Request.Context(), companyID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to retrieve instansi list", err.Error())
		return
	}

	var dtos []dto.InstansiResponse
	for _, i := range instansis {
		dtos = append(dtos, mapInstansiToDTO(i))
	}

	response.Success(c, http.StatusOK, "Successfully retrieved instansi list", dtos)
}

// GetInstansiByID handles GET /mpp/v1/instansi/:id
func (h *CatalogHandler) GetInstansiByID(c *gin.Context) {
	id := c.Param("id")

	i, err := h.repo.GetInstansiByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to retrieve instansi", err.Error())
		return
	}
	if i == nil {
		response.Error(c, http.StatusNotFound, "Instansi not found", "")
		return
	}

	response.Success(c, http.StatusOK, "Successfully retrieved instansi", mapInstansiToDTO(*i))
}

// ListLayananByInstansi handles GET /mpp/v1/instansi/:id/layanan
func (h *CatalogHandler) ListLayananByInstansi(c *gin.Context) {
	instansiID := c.Param("id")

	layanans, err := h.repo.ListLayananByInstansi(c.Request.Context(), instansiID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to retrieve layanan list", err.Error())
		return
	}

	var dtos []dto.JenisLayananResponse
	for _, l := range layanans {
		dtos = append(dtos, mapLayananToDTO(l))
	}

	response.Success(c, http.StatusOK, "Successfully retrieved layanan list", dtos)
}

func mapInstansiToDTO(i domain.Instansi) dto.InstansiResponse {
	return dto.InstansiResponse{
		ID:             i.ID,
		Name:           i.Name,
		Slug:           i.Slug,
		Prefix:         i.Prefix,
		Description:    i.Description,
		LogoURL:        i.LogoURL,
		OperatingHours: i.OperatingHours,
		QueueMode:      i.QueueMode,
	}
}

func mapLayananToDTO(l domain.JenisLayanan) dto.JenisLayananResponse {
	res := dto.JenisLayananResponse{
		ID:                     l.ID,
		InstansiID:             l.InstansiID,
		Name:                   l.Name,
		Description:            l.Description,
		EstimasiDurasiMenit:    l.EstimasiDurasiMenit,
		RequiresFoVerification: l.RequiresFoVerification,
		SyaratDokumen:          []dto.SyaratDokumenResponse{},
	}

	for _, s := range l.SyaratDokumen {
		res.SyaratDokumen = append(res.SyaratDokumen, dto.SyaratDokumenResponse{
			ID:         s.ID,
			Name:       s.Name,
			IsRequired: s.IsRequired,
			Notes:      s.Notes,
			Sort:       s.Sort,
		})
	}

	return res
}
