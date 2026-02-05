package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	// ID UUID (Generado automáticamente por la BD o el código)
	ID uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`

	FullName     string `gorm:"not null" json:"full_name"`
	Username     string `gorm:"unique;not null" json:"username"`
	PasswordHash string `gorm:"not null" json:"-"`
	Role         string `gorm:"default:'user'" json:"role"`

	// Campos de Auditoría estándar
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Habilita el Soft Delete (Borrado Lógico)
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName asegura que la tabla se llame 'users'
func (User) TableName() string {
	return "users"
}

type LoginRequest struct {
	Data string `json:"data"`
}

type AuthCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
