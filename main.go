package main

import (
	"delivery/db"
	"delivery/handlers"
	"log"
	"net/http"
)

func main() {
	// Connect to PostgreSQL
	db.Connect()

	// Initialize Redis once
	handlers.InitRedis()

	// Register routes
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Delivery Management System API!"))
	})

	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/create_order", handlers.CreateOrderHandler)
	http.HandleFunc("/orders", handlers.GetOrdersHandler)
	http.HandleFunc("/cancel_order", handlers.CancelOrderHandler)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
