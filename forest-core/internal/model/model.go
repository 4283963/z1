package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TreeRecord struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ImageURL    string    `gorm:"type:varchar(500);not null" json:"image_url"`
	Latitude    float64   `gorm:"type:decimal(10,8);not null" json:"latitude"`
	Longitude   float64   `gorm:"type:decimal(11,8);not null" json:"longitude"`
	DiseaseType string    `gorm:"type:varchar(50);not null;default:other" json:"disease_type"`
	Severity    int       `gorm:"type:int;not null;default:1" json:"severity"`
	Status      string    `gorm:"type:varchar(20);not null;default:pending" json:"status"`
	DroneID     string    `gorm:"type:varchar(50)" json:"drone_id"`
	RangerID    *uuid.UUID `gorm:"type:uuid" json:"ranger_id"`
	DispatchedAt *time.Time `json:"dispatched_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (TreeRecord) TableName() string {
	return "tree_records"
}

func (t *TreeRecord) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()
	return nil
}

func (t *TreeRecord) BeforeUpdate(tx *gorm.DB) error {
	t.UpdatedAt = time.Now()
	return nil
}

type DroneLog struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	DroneID   string    `gorm:"type:varchar(50);not null" json:"drone_id"`
	MissionID string    `gorm:"type:varchar(50)" json:"mission_id"`
	Latitude  float64   `gorm:"type:decimal(10,8)" json:"latitude"`
	Longitude float64   `gorm:"type:decimal(11,8)" json:"longitude"`
	CreatedAt time.Time `json:"created_at"`
}

func (DroneLog) TableName() string {
	return "drone_logs"
}

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Username     string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	PasswordHash string    `gorm:"type:varchar(255);not null" json:"-"`
	Role         string    `gorm:"type:varchar(20);not null;default:viewer" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

func (User) TableName() string {
	return "users"
}

type Ranger struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
	Phone       string    `gorm:"type:varchar(20);not null" json:"phone"`
	Area        string    `gorm:"type:varchar(200)" json:"area"`
	AreaCenterLat  float64 `gorm:"type:decimal(10,8)" json:"area_center_lat"`
	AreaCenterLng  float64 `gorm:"type:decimal(11,8)" json:"area_center_lng"`
	AreaRadius   float64 `gorm:"type:decimal(10,2);default:5000" json:"area_radius"`
	Status      string    `gorm:"type:varchar(20);not null;default:active" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Ranger) TableName() string {
	return "rangers"
}

type DispatchOrder struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TreeID     uuid.UUID `gorm:"type:uuid;not null;index" json:"tree_id"`
	RangerID   uuid.UUID `gorm:"type:uuid;not null;index" json:"ranger_id"`
	Status     string    `gorm:"type:varchar(20);not null;default:dispatched" json:"status"`
	Message    string    `gorm:"type:varchar(500)" json:"message"`
	DispatchedAt time.Time `json:"dispatched_at"`
	CompletedAt  *time.Time `json:"completed_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (DispatchOrder) TableName() string {
	return "dispatch_orders"
}
