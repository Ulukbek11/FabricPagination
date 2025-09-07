package models

import "time"

type Customer struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"size:100;not null"`
	Phone     string `gorm:"size:20;unique;not null"`
	Email     string `gorm:"size:100;unique"`
	Address   string
	CreatedAt time.Time
	Orders    []Order `gorm:"foreignKey:CustomerID"`
}
