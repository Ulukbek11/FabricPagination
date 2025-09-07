package models

import (
	"time"
)

type OrderStatus string

const (
	StatusNew      OrderStatus = "NEW"
	StatusPaid     OrderStatus = "PAID"
	StatusShipped  OrderStatus = "SHIPPED"
	StatusCanceled OrderStatus = "CANCELED"
)

type Order struct {
	ID         uint      `gorm:"primaryKey"`
	CustomerID uint      `gorm:"not null;index"`
	Customer   Customer  `gorm:"foreignKey:CustomerID"`
	OrderDate  time.Time `gorm:"autoCreateTime"`
	Deadline   *time.Time
	Status     OrderStatus `gorm:"type:order_status;default:'NEW'"`
	Items      []OrderItem `gorm:"foreignKey:OrderID"`
}
