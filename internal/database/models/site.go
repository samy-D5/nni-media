package models

import "time"

type Site struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"size:150;not null" json:"name"`
	Width     float64   `gorm:"type:decimal(10,2);not null" json:"width"`
	Height    float64   `gorm:"type:decimal(10,2);not null" json:"height"`
	Location  string    `gorm:"size:255;not null" json:"location"`
	Facing    string    `gorm:"size:50" json:"facing"`
	Type      string    `gorm:"size:50" json:"type"`
	Traffic   string    `gorm:"size:100" json:"traffic"`
	AreaID    uint      `gorm:"not null" json:"area_id"`
	CityID    uint      `gorm:"not null" json:"city_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	// Area       Area        `gorm:"foreignKey:AreaID"`
	// City       City        `gorm:"foreignKey:CityID"`
	// ImgUploads []ImgUpload `gorm:"foreignKey:SiteID"`
	// Tasks      []Task      `gorm:"foreignKey:SiteID"`
}
