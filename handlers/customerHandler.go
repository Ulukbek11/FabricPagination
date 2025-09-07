package handlers

import (
	"awesomeProject1/models"
	"awesomeProject1/pkg"
	"awesomeProject1/repo"
	"encoding/json"
	"net/http"
)

func CustomerHandler(w http.ResponseWriter, r *http.Request) {
	customers, err := repo.GetCustomers(pkg.DB)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(customers)
}

func CreateCustomerHandler(w http.ResponseWriter, r *http.Request) {
	var customer models.Customer
	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&customer); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := repo.CreateCustomer(pkg.DB, &customer); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(customer)
}
