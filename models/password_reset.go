package models

import "time"

type PasswordReset struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Email     string    `json:"email" gorm:"index"`
	OTP       string    `json:"-"` // hide from JSON responses
	ExpiresAt time.Time `json:"-"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
