package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
)

type CreateOrderRequest struct {
	PaymentMethod   string          `json:"payment_method"`
	ShippingAddress json.RawMessage `json:"shipping_address"`
}

type OrderCartItem struct {
	ProductID uint
	Name      string
	Price     float64
	Quantity  uint
	Stock     uint
}

func createOrderHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(userContextKey).(User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Unauthorized",
		})
		return
	}

	var request CreateOrderRequest

	if err := decodeJSON(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	if request.PaymentMethod != "credit_card" &&
		request.PaymentMethod != "bank_transfer" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid payment method",
		})
		return
	}

	var address map[string]any
	if len(request.ShippingAddress) == 0 ||
		json.Unmarshal(request.ShippingAddress, &address) != nil ||
		address == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid shipping address",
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

	rows, err := tx.Query(`
		SELECT
			p.id,
			p.name,
			p.price,
			ci.quantity,
			p.stock
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.user_id = ?
			AND p.is_active = TRUE
		FOR UPDATE
	`, user.ID)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch cart items",
		})
		return
	}

	items := []OrderCartItem{}
	var total float64

	for rows.Next() {
		var item OrderCartItem

		if err := rows.Scan(
			&item.ProductID,
			&item.Name,
			&item.Price,
			&item.Quantity,
			&item.Stock,
		); err != nil {
			rows.Close()
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to read cart items",
			})
			return
		}

		if item.Quantity == 0 || item.Quantity > item.Stock {
			rows.Close()
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "Insufficient product stock",
			})
			return
		}

		total += item.Price * float64(item.Quantity)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to read cart items",
		})
		return
	}
	rows.Close()

	if len(items) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Your cart is empty",
		})
		return
	}

	randomBytes := make([]byte, 8)
	if _, err := rand.Read(randomBytes); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to generate order code",
		})
		return
	}

	orderCode := "ORD-" + hex.EncodeToString(randomBytes)

	result, err := tx.Exec(`
		INSERT INTO orders (
			user_id,
			order_code,
			total,
			status,
			shipping_address,
			payment_method
		)
		VALUES (?, ?, ?, 'pending', ?, ?)
	`,
		user.ID,
		orderCode,
		total,
		string(request.ShippingAddress),
		request.PaymentMethod,
	)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to create order",
		})
		return
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve order ID",
		})
		return
	}

	for _, item := range items {
		_, err := tx.Exec(`
			INSERT INTO order_items (
				order_id,
				product_id,
				product_name,
				price,
				quantity
			)
			VALUES (?, ?, ?, ?, ?)
		`,
			orderID,
			item.ProductID,
			item.Name,
			item.Price,
			item.Quantity,
		)

		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to save order items",
			})
			return
		}

		result, err := tx.Exec(`
			UPDATE products
			SET stock = stock - ?
			WHERE id = ? AND stock >= ?
		`, item.Quantity, item.ProductID, item.Quantity)

		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to update product stock",
			})
			return
		}

		affected, err := result.RowsAffected()
		if err != nil || affected == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "Insufficient product stock",
			})
			return
		}
	}

	_, err = tx.Exec(`
		DELETE FROM cart_items
		WHERE user_id = ?
	`, user.ID)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to clear cart",
		})
		return
	}

	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to complete order",
		})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message":    "Order created successfully",
		"order_id":   orderID,
		"order_code": orderCode,
		"total":      total,
		"status":     "pending",
	})
}


func getOrdersHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(userContextKey).(User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Unauthorized",
		})
		return
	}

	rows, err := db.Query(`
		SELECT
			id,
			order_code,
			total,
			status,
			payment_method,
			DATE_FORMAT(created_at, '%Y-%m-%d %H:%i:%s')
		FROM orders
		WHERE user_id = ?
		ORDER BY created_at DESC
	`, user.ID)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch orders",
		})
		return
	}
	defer rows.Close()

	type Order struct {
		ID            uint    `json:"id"`
		OrderCode     string  `json:"order_code"`
		Total         float64 `json:"total"`
		Status        string  `json:"status"`
		PaymentMethod string  `json:"payment_method"`
		CreatedAt     string  `json:"created_at"`
	}

	orders := []Order{}

	for rows.Next() {
		var order Order

		if err := rows.Scan(
			&order.ID,
			&order.OrderCode,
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

func getOrderDetailHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(userContextKey).(User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Unauthorized",
		})
		return
	}

	orderID, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil || orderID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid order ID",
		})
		return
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
		Total           float64     `json:"total"`
		Status          string      `json:"status"`
		PaymentMethod   string      `json:"payment_method"`
		ShippingAddress string      `json:"shipping_address"`
		CreatedAt       string      `json:"created_at"`
		Items           []OrderItem `json:"items"`
	}

	var order OrderDetail

	err = db.QueryRow(`
		SELECT
			id,
			order_code,
			total,
			status,
			payment_method,
			shipping_address,
			DATE_FORMAT(created_at, '%Y-%m-%d %H:%i:%s')
		FROM orders
		WHERE id = ? AND user_id = ?
	`, orderID, user.ID).Scan(
		&order.ID,
		&order.OrderCode,
		&order.Total,
		&order.Status,
		&order.PaymentMethod,
		&order.ShippingAddress,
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

	rows, err := db.Query(`
		SELECT
			id,
			product_id,
			product_name,
			price,
			quantity
		FROM order_items
		WHERE order_id = ?
		ORDER BY id ASC
	`, orderID)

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
			id := uint(productID.Int64)
			item.ProductID = &id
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

var _ = sql.ErrNoRows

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

type UpdateOrderStatusRequest struct {
	Status string `json:"status"`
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