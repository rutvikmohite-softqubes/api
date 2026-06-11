package models

import "time"

type Portfolio struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Type       string    `gorm:"type:varchar(20);not null" json:"type"` // stock or crypto
	Name       string    `gorm:"type:varchar(100);not null" json:"name"`
	BuyingDate time.Time `gorm:"type:date;not null" json:"buying_date"`
	Price      float64   `gorm:"type:decimal(15,2);not null" json:"price"`
	PricePer   float64   `gorm:"type:decimal(15,2);not null" json:"price_per"`
	Quantity   float64   `gorm:"type:decimal(15,4);not null" json:"quantity"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
