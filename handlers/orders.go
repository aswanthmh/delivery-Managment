package handlers

import (
	"delivery/db"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// Order struct matches your PostgreSQL table
type Order struct {
	ID       int    `json:"id"`
	UserID   int    `json:"user_id"`
	Item     string `json:"item"`
	Quantity int    `json:"quantity"`
	Status   string `json:"status"`
}

// CreateOrderHandler handles creating new orders
func CreateOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var order Order
	err := json.NewDecoder(r.Body).Decode(&order)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	order.Status = "created"

	// Insert into PostgreSQL
	query := `INSERT INTO orders (user_id, item, quantity, status) VALUES ($1, $2, $3, $4) RETURNING id`
	err = db.DB.QueryRow(query, order.UserID, order.Item, order.Quantity, order.Status).Scan(&order.ID)
	if err != nil {
		log.Println("DB error:", err) // <-- Logs the exact DB error
		http.Error(w, "Error saving order", http.StatusInternalServerError)
		return
	}

	// Asynchronous status updates
	go func(o *Order) {
		statuses := []string{"dispatched", "in_transit", "delivered"}
		for _, s := range statuses {
			time.Sleep(5 * time.Second)
			_, _ = db.DB.Exec("UPDATE orders SET status=$1 WHERE id=$2 AND status != 'cancelled'", s, o.ID)
		}
	}(&order)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

// GetOrdersHandler fetches all orders from PostgreSQL
func GetOrdersHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query("SELECT id, user_id, item, quantity, status FROM orders")
	if err != nil {
		log.Println("DB error:", err)
		http.Error(w, "Error fetching orders", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		err := rows.Scan(&o.ID, &o.UserID, &o.Item, &o.Quantity, &o.Status)
		if err != nil {
			log.Println("DB error:", err)
			http.Error(w, "Error reading order", http.StatusInternalServerError)
			return
		}
		orders = append(orders, o)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

// CancelOrderHandler cancels an order by updating its status
func CancelOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	type CancelRequest struct {
		ID int `json:"id"`
	}

	var req CancelRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	res, err := db.DB.Exec("UPDATE orders SET status='cancelled' WHERE id=$1 AND status != 'delivered'", req.ID)
	if err != nil {
		log.Println("DB error:", err)
		http.Error(w, "Error cancelling order", http.StatusInternalServerError)
		return
	}

	count, _ := res.RowsAffected()
	if count == 0 {
		http.Error(w, "Order not found or already delivered", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"Order cancelled successfully"}`))
}
