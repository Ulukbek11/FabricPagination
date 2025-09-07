package models

import "time"

type Fabric struct {
	ID          uint    `gorm:"primaryKey"`
	Name        string  `gorm:"size:100;not null"`
	Type        string  `gorm:"size:50"`
	Composition string  `gorm:"size:100"`
	Width       float64 `gorm:"type:numeric(5,2)"`
	Density     int
	Color       string  `gorm:"size:50"`
	Price       float64 `gorm:"type:numeric(10,2);not null"`
	Stock       float64 `gorm:"type:numeric(10,2);default:0"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
