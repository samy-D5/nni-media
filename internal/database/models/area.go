package models

import "time"

type Area struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	CityID    uint      `gorm:"not null" json:"city_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	// City       City       `gorm:"foreignKey:CityID"`
	// Sites      []Site     `gorm:"foreignKey:AreaID"`
	// ImgUploads []ImgUpload `gorm:"foreignKey:AreaID"`
	// Tasks      []Task      `gorm:"foreignKey:AreaID"`
}
