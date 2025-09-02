package models

import "time"

type City struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"size:100;unique;not null" json:"name"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	// Areas      []Area      `gorm:"foreignKey:CityID"`
	// Sites      []Site      `gorm:"foreignKey:CityID"`
	// ImgUploads []ImgUpload `gorm:"foreignKey:CityID"`
	// Tasks      []Task      `gorm:"foreignKey:CityID"`
}
