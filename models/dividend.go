package models

import "time"

type Dividend struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	StockName    string    `gorm:"type:varchar(100);not null" json:"stock_name"`
	CurrentPrice float64   `gorm:"type:decimal(10,2);not null" json:"current_price"`
	Dividend     float64   `gorm:"type:decimal(10,2);not null" json:"dividend"`
	ExDate       time.Time `gorm:"type:date;not null" json:"ex_date"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
