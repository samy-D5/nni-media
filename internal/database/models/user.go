package models

import (
	"time"

	"gorm.io/datatypes"
)

type User struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string         `gorm:"size:100;unique;not null" json:"username"`
	Password  string         `gorm:"size:255;not null" json:"-"`
	FirstName string         `gorm:"size:100" json:"first_name"`
	LastName  string         `gorm:"size:100" json:"last_name"`
	Mobile    string         `gorm:"size:20;unique;not null" json:"mobile"`
	IsActive  bool           `gorm:"default:false" json:"is_active"`
	IsAdmin   bool           `gorm:"default:false" json:"is_admin"`
	Cities    datatypes.JSON `gorm:"type:json;not null" json:"cities"` // ✅ JSON field
	Token     string         `gorm:"size:500" json:"token"`            // ✅ token column
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	// Tasks      []Task      `gorm:"foreignKey:UserID"`
	// ImgUploads []ImgUpload `gorm:"foreignKey:UserID"`
}
