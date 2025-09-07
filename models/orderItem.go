package models

type OrderItem struct {
	ID       uint    `gorm:"primaryKey"`
	OrderID  uint    `gorm:"not null;index"`
	FabricID uint    `gorm:"not null;index"`
	Quantity float64 `gorm:"type:numeric(10,2);not null"`
	Price    float64 `gorm:"type:numeric(10,2);not null"`
}
