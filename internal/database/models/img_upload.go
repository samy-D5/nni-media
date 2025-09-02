package models

import "time"

type ImgUpload struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UploadTypeID uint      `gorm:"not null" json:"upload_type_id"`
	CityID       uint      `gorm:"not null" json:"city_id"`
	AreaID       uint      `gorm:"not null" json:"area_id"`
	SiteID       uint      `gorm:"not null" json:"site_id"`
	SiteDetails string    `gorm:"size:255" json:"site_details"`
	ImgURL       string    `gorm:"size:255;not null" json:"img_url"`
	UserID       uint      `gorm:"not null" json:"user_id"`
	Latitude     float64   `gorm:"type:decimal(10,8)" json:"latitude"`
	Longitude    float64   `gorm:"type:decimal(11,8)" json:"longitude"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	
	// Relations
	// UploadType UploadType `gorm:"foreignKey:UploadTypeID"`
	// City       City       `gorm:"foreignKey:CityID"`
	// Area       Area       `gorm:"foreignKey:AreaID"`
	// Site       Site       `gorm:"foreignKey:SiteID"`
	// User       User       `gorm:"foreignKey:UserID"`
}
