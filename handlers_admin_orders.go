package main

import (
	"database/sql"
	"net/http"
	"strconv"
)

type UpdateOrderStatusRequest struct {
	Status string `json:"status"`
}

type AdminOrder struct {
	ID            uint    `json:"id"`
	OrderCode     string  `json:"order_code"`
	CustomerName  string  `json:"customer_name"`
	CustomerEmail string  `json:"customer_email"`
	Total         float64 `json:"total"`
	Status        string  `json:"status"`
	PaymentMethod string  `json:"payment_method"`
	CreatedAt     string  `json:"created_at"`
}

type OrderItem struct {
	ID          uint    `json:"id"`
	ProductID   *uint   `json:"product_id"`
	ProductName string  `json:"product_name"`
	Price       float64 `json:"price"`
	Quantity    uint    `json:"quantity"`
	Subtotal    float64 `json:"subtotal"`
}

type OrderDetail struct {
	ID              uint        `json:"id"`
	OrderCode       string      `json:"order_code"`
	CustomerName    string      `json:"customer_name"`
	CustomerEmail   string      `json:"customer_email"`
	Total           float64     `json:"total"`
	Status          string      `json:"status"`
	PaymentMethod   string      `json:"payment_method"`
	ShippingAddress string      `json:"shipping_address"`
	CreatedAt       string      `json:"created_at"`
	Items           []OrderItem `json:"items"`
}

func adminOrdersHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT
			o.id,
			o.order_code,
			u.name,
			u.email,
			o.total,
			o.status,
			o.payment_method,
			DATE_FORMAT(o.created_at, '%Y-%m-%d %H:%i:%s')
		FROM orders o
		JOIN users u ON u.id = o.user_id
		ORDER BY o.created_at DESC
	`)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch orders",
		})
		return
	}
	defer rows.Close()

	orders := []AdminOrder{}

	for rows.Next() {
		var order AdminOrder

		if err := rows.Scan(
			&order.ID,
			&order.OrderCode,
			&order.CustomerName,
			&order.CustomerEmail,
			&order.Total,
			&order.Status,
			&order.PaymentMethod,
			&order.CreatedAt,
		); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to read orders",
			})
			return
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to read orders",
		})
		return
	}

	writeJSON(w, http.StatusOK, orders)
}

func adminOrderDetailHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid order ID",
		})
		return
	}

	var order OrderDetail
	var address sql.NullString

	err = db.QueryRow(`
		SELECT
			o.id,
			o.order_code,
			u.name,
			u.email,
			o.total,
			o.status,
			o.payment_method,
			o.shipping_address,
			DATE_FORMAT(o.created_at, '%Y-%m-%d %H:%i:%s')
		FROM orders o
		JOIN users u ON u.id = o.user_id
		WHERE o.id = ?
	`, id).Scan(
		&order.ID,
		&order.OrderCode,
		&order.CustomerName,
		&order.CustomerEmail,
		&order.Total,
		&order.Status,
		&order.PaymentMethod,
		&address,
		&order.CreatedAt,
	)

	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "Order not found",
		})
		return
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch order",
		})
		return
	}

	if address.Valid {
		order.ShippingAddress = address.String
	}

	rows, err := db.Query(`
		SELECT id, product_id, product_name, price, quantity
		FROM order_items
		WHERE order_id = ?
		ORDER BY id ASC
	`, id)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch order items",
		})
		return
	}
	defer rows.Close()

	order.Items = []OrderItem{}

	for rows.Next() {
		var item OrderItem
		var productID sql.NullInt64

		if err := rows.Scan(
			&item.ID,
			&productID,
			&item.ProductName,
			&item.Price,
			&item.Quantity,
		); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to read order items",
			})
			return
		}

		if productID.Valid {
			value := uint(productID.Int64)
			item.ProductID = &value
		}

		item.Subtotal = item.Price * float64(item.Quantity)
		order.Items = append(order.Items, item)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to read order items",
		})
		return
	}

	writeJSON(w, http.StatusOK, order)
}

func updateAdminOrderStatusHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid order ID",
		})
		return
	}

	var request UpdateOrderStatusRequest

	if err := decodeJSON(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	if request.Status != "processed" && request.Status != "cancelled" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid order status",
		})
		return
	}

	tx, err := db.Begin()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to start transaction",
		})
		return
	}
	defer tx.Rollback()

	var currentStatus string

	err = tx.QueryRow(`
		SELECT status
		FROM orders
		WHERE id = ?
		FOR UPDATE
	`, id).Scan(&currentStatus)

	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "Order not found",
		})
		return
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch order status",
		})
		return
	}

	if currentStatus != "pending" {
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": "Only pending orders can be updated",
		})
		return
	}

	if request.Status == "cancelled" {
		_, err = tx.Exec(`
			UPDATE products p
			JOIN order_items oi ON oi.product_id = p.id
			SET p.stock = p.stock + oi.quantity
			WHERE oi.order_id = ?
		`, id)

		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to restore product stock",
			})
			return
		}
	}

	_, err = tx.Exec(`
		UPDATE orders
		SET status = ?
		WHERE id = ? AND status = 'pending'
	`, request.Status, id)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to update order status",
		})
		return
	}

	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to complete status update",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Order status updated successfully",
		"status":  request.Status,
	})
}
