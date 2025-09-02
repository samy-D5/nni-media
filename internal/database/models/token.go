package models

import "time"

type Token struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint      `gorm:"not null" json:"user_id"`
	Token        string    `gorm:"size:512;not null" json:"token"`
	IsBlacklisted bool     `gorm:"default:false" json:"is_blacklisted"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	ExpiresAt    time.Time `json:"expires_at"`
}
