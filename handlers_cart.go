package main

import (
	"database/sql"
	"net/http"
	"strconv"
)

type CartItem struct {
	ID        uint    `json:"id"`
	ProductID uint    `json:"product_id"`
	Name      string  `json:"name"`
	Brand     *string `json:"brand"`
	Slug      string  `json:"slug"`
	Price     float64 `json:"price"`
	ImageURL  *string `json:"image_url"`
	Quantity  uint    `json:"quantity"`
	Stock     uint    `json:"stock"`
	Subtotal float64 `json:"subtotal"`
}

func getCartHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(userContextKey).(User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Unauthorized",
		})
		return
	}

	rows, err := db.Query(`
		SELECT
			ci.id,
			p.id,
			p.name,
			p.brand,
			p.slug,
			p.price,
			p.image_url,
			ci.quantity,
			p.stock
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.user_id = ? AND p.is_active = TRUE
		ORDER BY ci.created_at DESC
	`, user.ID)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch cart",
		})
		return
	}
	defer rows.Close()

	items := []CartItem{}

	for rows.Next() {
		var item CartItem
		var brand, imageURL sql.NullString

		err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.Name,
			&brand,
			&item.Slug,
			&item.Price,
			&imageURL,
			&item.Quantity,
			&item.Stock,
		)

		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to read cart items",
			})
			return
		}

		if brand.Valid {
			item.Brand = &brand.String
		}

		if imageURL.Valid {
			item.ImageURL = &imageURL.String
		}

		item.Subtotal = item.Price * float64(item.Quantity)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to read cart items",
		})
		return
	}

	writeJSON(w, http.StatusOK, items)
}

func addCartItemHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(userContextKey).(User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Unauthorized",
		})
		return
	}

	var request struct {
		ProductID uint `json:"product_id"`
	}

	if err := decodeJSON(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	if request.ProductID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid product ID",
		})
		return
	}

	var stock uint

	err := db.QueryRow(`
		SELECT stock
		FROM products
		WHERE id = ? AND is_active = TRUE
	`, request.ProductID).Scan(&stock)

	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "Product not found",
		})
		return
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to check product stock",
		})
		return
	}

	if stock == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Product is out of stock",
		})
		return
	}

	_, err = db.Exec(`
		INSERT INTO cart_items (user_id, product_id, quantity)
		VALUES (?, ?, 1)
		ON DUPLICATE KEY UPDATE quantity = quantity + 1
	`, user.ID, request.ProductID)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to add product to cart",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Product added to cart",
	})
}

func updateCartItemHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(userContextKey).(User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Unauthorized",
		})
		return
	}

	itemID, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil || itemID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid cart item ID",
		})
		return
	}

	var request struct {
		Quantity uint `json:"quantity"`
	}

	if err := decodeJSON(r, &request); err != nil || request.Quantity == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Quantity must be greater than zero",
		})
		return
	}

	result, err := db.Exec(`
		UPDATE cart_items ci
		JOIN products p ON p.id = ci.product_id
		SET ci.quantity = ?
		WHERE ci.id = ?
			AND ci.user_id = ?
			AND p.is_active = TRUE
			AND p.stock >= ?
	`, request.Quantity, itemID, user.ID, request.Quantity)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to update cart item",
		})
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to update cart item",
		})
		return
	}

	if affected == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Cart item not found or insufficient stock",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Cart quantity updated",
	})
}

func deleteCartItemHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(userContextKey).(User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Unauthorized",
		})
		return
	}

	itemID, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil || itemID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid cart item ID",
		})
		return
	}

	result, err := db.Exec(`
		DELETE FROM cart_items
		WHERE id = ? AND user_id = ?
	`, itemID, user.ID)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to remove cart item",
		})
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to remove cart item",
		})
		return
	}

	if affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "Cart item not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Product removed from cart",
	})
}