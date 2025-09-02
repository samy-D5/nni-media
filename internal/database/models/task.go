package models

import "time"

type Task struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Title       string    `gorm:"size:150;not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	CityID      uint      `gorm:"not null" json:"city_id"`
	AreaID      uint      `gorm:"not null" json:"area_id"`
	SiteID      uint      `gorm:"not null" json:"site_id"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	Status      string    `gorm:"type:enum('pending','completed');default:'pending'" json:"status"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	CreatedBy   uint      `gorm:"not null" json:"created_by"`

	// Relations
	// City   City `gorm:"foreignKey:CityID"`
	// Area   Area `gorm:"foreignKey:AreaID"`
	// Site   Site `gorm:"foreignKey:SiteID"`
	// User   User `gorm:"foreignKey:UserID"`
	// Author User `gorm:"foreignKey:CreatedBy"`
}
