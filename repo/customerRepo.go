package repo

import (
	"awesomeProject1/models"
	"gorm.io/gorm"
)

func CreateCustomer(db *gorm.DB, customer *models.Customer) error {
	return db.Create(customer).Error
}

func GetCustomers(db *gorm.DB) ([]models.Customer, error) {
	var customers []models.Customer

	err := db.Preload("Orders").Find(&customers).Error

	return customers, err
}

// Обновить заказ
func UpdateCustomer(db *gorm.DB, order *models.Customer) error {
	return db.Save(order).Error
}

// Удалить заказ
func DeleteCustomer(db *gorm.DB, id uint) error {
	return db.Delete(&models.Customer{}, id).Error
}
