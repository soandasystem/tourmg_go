package ports

import (
	"context"

	"tourmanager/core/models"

	"github.com/antoniomarfa/hexatools/repository"
)

// ActivitiesRepositoy interface
type ActivitiesRepository interface {
	repository.Repository
}

// ActivitiesService interface
type ActivitiesService interface {
	Create(ctx context.Context, activities models.CreateActivitiesReq) (string, error)
	GetAll(ctx context.Context, filter map[string]interface{}) (*models.ActivitiesListResponse, error)
	GetByID(ctx context.Context, ID string) (models.ActivitiesResp, error)
	Update(ctx context.Context, ID string, activities models.UpdateActivitiesReq) error
	Delete(ctx context.Context, ID string) error
}
