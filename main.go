package main

import (
	"awesomeProject1/handlers"
	"awesomeProject1/models"
	"awesomeProject1/pkg"
	"log"
	"net/http"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	pkg.ConnectDB()
	db := pkg.DB

	pkg.DB.Exec(`
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'order_status') THEN
        CREATE TYPE order_status AS ENUM ('NEW','PAID','SHIPPED','CANCELED');
    END IF;
END
$$;
`)

	db.AutoMigrate(&models.Fabric{}, &models.Customer{}, &models.Order{}, &models.OrderItem{})

	http.HandleFunc("/orders", handlers.OrdersHandler)
	http.HandleFunc("/orders/create", handlers.CreateOrderHandler)
	http.HandleFunc("/orders/update", handlers.UpdateOrderHandler)
	http.HandleFunc("/orders/delete", handlers.DeleteOrderHandler)

	http.HandleFunc("/customers", handlers.CustomerHandler)
	http.HandleFunc("/customers/create", handlers.CreateCustomerHandler)

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
