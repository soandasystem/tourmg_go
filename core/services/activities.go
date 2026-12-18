package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tourmanager/config"
	"tourmanager/core/models"
	"tourmanager/core/ports"

	"github.com/antoniomarfa/hexatools/wrappers"
)

// rolesService adapter of an user service
type activitiesService struct {
	config     config.Config
	repository ports.ActivitiesRepository
}

// NewURolesService creates a new user service
func NewActivitiesService(cfg config.Config, repo ports.ActivitiesRepository) ports.ActivitiesService {
	return &activitiesService{
		config:     cfg,
		repository: repo,
	}
}

// Create roles
func (p *activitiesService) Create(ctx context.Context, activities models.CreateActivitiesReq) (string, error) {

	now := time.Now().UTC()
	activities.CreatedDate = now
	activities.UpdatedDate = now
	insertedID, err := p.repository.Create(ctx, models.CreateActivitiesReq(activities))
	if err != nil {
		return "", err
	}

	return insertedID, err
}

// GetAll users
func (p *activitiesService) GetAll(ctx context.Context, filter map[string]interface{}) (*models.ActivitiesListResponse, error) {
	// Obtiene los roles desde el repositorio
	result, err := p.repository.Get(ctx, filter, nil, nil)
	if err != nil {
		return nil, err
	}

	// Convierte los resultados
	if len(result) == 0 {
		return &models.ActivitiesListResponse{
			Items:      []models.ActivitiesResp{},
			TotalCount: 0,
		}, nil
	}

	response, ok := result[0].(models.ActivitiesListResponse)
	if !ok {
		return nil, fmt.Errorf("tipo de respuesta inesperado del repositorio")
	}

	return &response, nil
}

// GetByID user
func (p *activitiesService) GetByID(ctx context.Context, ID string) (resp models.ActivitiesResp, err error) {
	activities, err := p.repository.GetByID(ctx, ID)

	if err != nil {
		return resp, fmt.Errorf("actividad con ID %s no encontrado", ID)
	}

	if activities == nil {
		// Si no se encuentra el colegio (colegios es nil), devolver un valor en blanco y un error
		return models.ActivitiesResp{}, fmt.Errorf("comuna con ID %s no encontrado", ID)
	}

	resp = *activities.(*models.ActivitiesResp)

	return resp, nil
}

// Update user
func (p *activitiesService) Update(ctx context.Context, ID string, activities models.UpdateActivitiesReq) (err error) {

	dbActivities, err := p.GetByID(ctx, ID)
	if err != nil {
		return
	}
	// Actualizar los campos solo si no son nil
	if activities.ProgramID != nil {
		dbActivities.ProgramID = *activities.ProgramID
	}
	if activities.DayNumber != nil {
		dbActivities.DayNumber = *activities.DayNumber
	}
	if activities.ActivityOrder != nil {
		dbActivities.ActivityOrder = *activities.ActivityOrder
	}
	if activities.ActivityDate != nil {
		dbActivities.ActivityDate = *activities.ActivityDate
	}
	if activities.StartTime != nil {
		dbActivities.StartTime = *activities.StartTime
	}
	if activities.EndTime != nil {
		dbActivities.EndTime = *activities.EndTime
	}
	if activities.Name != nil {
		dbActivities.Name = *activities.Name
	}
	if activities.Description != nil {
		dbActivities.Description = *activities.Description
	}
	if activities.Location != nil {
		dbActivities.Location = *activities.Location
	}
	if activities.Latitude != nil {
		dbActivities.Latitude = *activities.Latitude
	}
	if activities.Longitude != nil {
		dbActivities.Longitude = *activities.Longitude
	}
	if activities.Type != nil {
		dbActivities.Type = *activities.Type
	}
	if activities.Mandatory != nil {
		dbActivities.Mandatory = *activities.Mandatory
	}
	if activities.Active != nil {
		dbActivities.Active = *activities.Active
	}
	// Actualizar la fecha de modificación
	dbActivities.UpdatedDate = time.Now().UTC()

	// Llamar al repositorio para actualizar la entidad
	activityToUpdate := models.Activity{
		ID:            dbActivities.ID,
		ProgramID:     dbActivities.ProgramID,
		DayNumber:     dbActivities.DayNumber,
		ActivityOrder: dbActivities.ActivityOrder,
		ActivityDate:  dbActivities.ActivityDate,
		StartTime:     dbActivities.StartTime,
		EndTime:       dbActivities.EndTime,
		Name:          dbActivities.Name,
		Description:   dbActivities.Description,
		Location:      dbActivities.Location,
		Latitude:      dbActivities.Latitude,
		Longitude:     dbActivities.Longitude,
		Type:          dbActivities.Type,
		Mandatory:     dbActivities.Mandatory,
		Active:        dbActivities.Active,
		CreatedDate:   dbActivities.CreatedDate,
		UpdatedDate:   dbActivities.UpdatedDate,
	}
	err = p.repository.Update(ctx, ID, activityToUpdate)

	return err
}

// Delete user
func (p *activitiesService) Delete(ctx context.Context, ID string) (err error) {
	err = p.repository.Delete(ctx, ID, nil)
	if errors.Is(err, wrappers.NonExistentErr) {
		err = wrappers.NewNonExistentErr(fmt.Errorf("ID %s not found", ID))
	}

	return err
}
