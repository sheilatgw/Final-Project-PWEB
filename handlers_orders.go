package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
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

var _ = sql.ErrNoRows
