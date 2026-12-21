package models

import (
	"time"
)

type Activity struct {
	ID            int64     `json:"_id,omitempty"`
	ProgramID     int64     `json:"program_id" gorm:"not null;index"`
	DayNumber     int       `json:"day_number" gorm:"not null;default:1"`
	ActivityOrder int       `json:"activity_order" gorm:"not null;default:1"`
	ActivityDate  time.Time `json:"activity_date" gorm:"type:date"`
	StartTime     string    `json:"start_time" gorm:"type:time"`
	EndTime       string    `json:"end_time" gorm:"type:time"`
	Name          string    `json:"name" gorm:"type:varchar(200);not null"`
	Description   string    `json:"description" gorm:"type:text"`
	Location      string    `json:"location" gorm:"type:varchar(255)"`
	Latitude      float64   `json:"latitude" gorm:"type:decimal(10,7)"`
	Longitude     float64   `json:"longitude" gorm:"type:decimal(10,7)"`
	Type          string    `json:"type" gorm:"type:varchar(50)"`
	Mandatory     bool      `json:"mandatory" gorm:"not null;default:false"`
	Active        bool      `json:"active" gorm:"not null;default:true"`
	CompanyId     int64     `json:"company_id"`
	CreatedDate   time.Time `json:"created_date"`
	UpdatedDate   time.Time `json:"updated_date"`
}

func (Activity) TableName() string {
	return "activities"
}

// Resp  response struct
type ActivitiesResp struct {
	ID            int64          `json:"id"`
	ProgramID     int64          `json:"program_id" gorm:"not null;index"`
	Program       ProgramsReport `json:"programs" gorm:"foreignKey:ProgramID;references:ID"`
	DayNumber     int            `json:"day_number" gorm:"not null;default:1"`
	ActivityOrder int            `json:"activity_order" gorm:"not null;default:1"`
	ActivityDate  time.Time      `json:"activity_date" gorm:"type:date"`
	StartTime     string         `json:"start_time" gorm:"type:time"`
	EndTime       string         `json:"end_time" gorm:"type:time"`
	Name          string         `json:"name" gorm:"type:varchar(200);not null"`
	Description   string         `json:"description" gorm:"type:text"`
	Location      string         `json:"location" gorm:"type:varchar(255)"`
	Latitude      float64        `json:"latitude" gorm:"type:decimal(10,7)"`
	Longitude     float64        `json:"longitude" gorm:"type:decimal(10,7)"`
	Type          string         `json:"type" gorm:"type:varchar(50)"`
	Mandatory     bool           `json:"mandatory" gorm:"not null;default:false"`
	Active        bool           `json:"active" gorm:"not null;default:true"`
	CompanyId     int64          `json:"company_id"`
	CreatedDate   time.Time      `json:"created_date"`
	UpdatedDate   time.Time      `json:"updated_date"`
}

func (ActivitiesResp) TableName() string {
	return "activities"
}

type ActivitiesListResponse struct {
	Items      []ActivitiesResp `json:"items"`
	TotalCount int64            `json:"totalCount"`
	Page       int              `json:"page"`
	TotalPages int64            `json:"totalPages"`
	PageSize   int              `json:"pageSize"`
}

// Create---Req  request struct
type CreateActivitiesReq struct {
	ID            int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	ProgramID     int64     `json:"program_id" gorm:"not null;index"`
	DayNumber     int       `json:"day_number" gorm:"not null;default:1"`
	ActivityOrder int       `json:"activity_order" gorm:"not null;default:1"`
	ActivityDate  time.Time `json:"activity_date" gorm:"type:date"`
	StartTime     string    `json:"start_time" gorm:"type:time"`
	EndTime       string    `json:"end_time" gorm:"type:time"`
	Name          string    `json:"name" gorm:"type:varchar(200);not null"`
	Description   string    `json:"description" gorm:"type:text"`
	Location      string    `json:"location" gorm:"type:varchar(255)"`
	Latitude      float64   `json:"latitude" gorm:"type:decimal(10,7)"`
	Longitude     float64   `json:"longitude" gorm:"type:decimal(10,7)"`
	Type          string    `json:"type" gorm:"type:varchar(50)"`
	Mandatory     bool      `json:"mandatory" gorm:"not null;default:false"`
	Active        bool      `json:"active" gorm:"not null;default:true"`
	CompanyId     int64     `json:"company_id"`
	CreatedDate   time.Time `json:"created_date"`
	UpdatedDate   time.Time `json:"updated_date"`
}

func (CreateActivitiesReq) TableName() string {
	return "activities"
}

type UpdateActivitiesReq struct {
	ID            int64      `json:"-"`
	ProgramID     *int64     `json:"program_id" gorm:"not null;index"`
	DayNumber     *int       `json:"day_number" gorm:"not null;default:1"`
	ActivityOrder *int       `json:"activity_order" gorm:"not null;default:1"`
	ActivityDate  *time.Time `json:"activity_date" gorm:"type:date"`
	StartTime     *string    `json:"start_time" gorm:"type:time"`
	EndTime       *string    `json:"end_time" gorm:"type:time"`
	Name          *string    `json:"name" gorm:"type:varchar(200);not null"`
	Description   *string    `json:"description" gorm:"type:text"`
	Location      *string    `json:"location" gorm:"type:varchar(255)"`
	Latitude      *float64   `json:"latitude" gorm:"type:decimal(10,7)"`
	Longitude     *float64   `json:"longitude" gorm:"type:decimal(10,7)"`
	Type          *string    `json:"type" gorm:"type:varchar(50)"`
	Mandatory     *bool      `json:"mandatory" gorm:"not null;default:false"`
	Active        *bool      `json:"active" gorm:"not null;default:true"`
	CompanyId     *int64     `json:"company_id"`
	CreatedDate   time.Time  `json:"created_date"`
	UpdatedDate   time.Time  `json:"updated_date"`
}

func (UpdateActivitiesReq) TableName() string {
	return "activities"
}

type ActivitiesInf struct {
	ID            int64     `json:"id"`
	ProgramID     int64     `json:"program_id" gorm:"not null;index"`
	DayNumber     int       `json:"day_number" gorm:"not null;default:1"`
	ActivityOrder int       `json:"activity_order" gorm:"not null;default:1"`
	ActivityDate  time.Time `json:"activity_date" gorm:"type:date"`
	StartTime     string    `json:"start_time" gorm:"type:time"`
	EndTime       string    `json:"end_time" gorm:"type:time"`
	Name          string    `json:"name" gorm:"type:varchar(200);not null"`
	Description   string    `json:"description" gorm:"type:text"`
	Location      string    `json:"location" gorm:"type:varchar(255)"`
	Latitude      float64   `json:"latitude" gorm:"type:decimal(10,7)"`
	Longitude     float64   `json:"longitude" gorm:"type:decimal(10,7)"`
	Type          string    `json:"type" gorm:"type:varchar(50)"`
	Mandatory     bool      `json:"mandatory" gorm:"not null;default:false"`
	Active        bool      `json:"active" gorm:"not null;default:true"`
	CompanyId     int64     `json:"company_id"`
	CreatedDate   time.Time `json:"created_date"`
	UpdatedDate   time.Time `json:"updated_date"`
}

func (ActivitiesInf) TableName() string {
	return "activities"
}
