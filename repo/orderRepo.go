package repo

import (
	"awesomeProject1/models"
	"gorm.io/gorm"
)

// Создать заказ
func CreateOrder(db *gorm.DB, order *models.Order) error {
	return db.Create(order).Error
}

// Получить заказ по ID
func GetOrderByID(db *gorm.DB, id uint) (models.Order, error) {
	var order models.Order
	err := db.Preload("Items").Preload("Customer").First(&order, id).Error
	return order, err
}

// Получить заказы с пагинацией
func GetOrders(db *gorm.DB, page, pageSize int) ([]models.Order, error) {
	var orders []models.Order
	offset := (page - 1) * pageSize
	err := db.Preload("Items").Preload("Customer").
		Order("order_date ASC").
		Limit(pageSize).Offset(offset).
		Find(&orders).Error
	return orders, err
}

// Обновить заказ
func UpdateOrder(db *gorm.DB, order *models.Order) error {
	return db.Save(order).Error
}

// Удалить заказ
func DeleteOrder(db *gorm.DB, id uint) error {
	return db.Delete(&models.Order{}, id).Error
}
