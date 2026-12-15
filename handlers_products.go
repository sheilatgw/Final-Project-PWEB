package main

import (
	"database/sql"
	"net/http"
)

type Product struct {
	ID           uint64  `json:"id"`
	CategoryID   uint64  `json:"category_id"`
	Name         string  `json:"name"`
	Brand        *string `json:"brand"`
	Slug         string  `json:"slug"`
	Description  *string `json:"description"`
	Price        float64 `json:"price"`
	ImageURL     *string `json:"image_url"`
	Stock        uint64  `json:"stock"`
	IsBestseller bool    `json:"is_bestseller"`
}

func productsHandler(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT
			id, category_id, name, brand, slug,
			description, price, image_url, stock, is_bestseller
		FROM products
		WHERE is_active = TRUE
	`

	args := []any{}

	if r.URL.Query().Get("bestseller") == "true" {
		query += ` AND is_bestseller = TRUE`
	}

	query += ` ORDER BY created_at DESC`

	rows, err := db.Query(query, args...)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch products",
		})
		return
	}
	defer rows.Close()

	products := []Product{}

	for rows.Next() {
		var product Product
		var brand, description, imageURL sql.NullString

		err := rows.Scan(
			&product.ID,
			&product.CategoryID,
			&product.Name,
			&brand,
			&product.Slug,
			&description,
			&product.Price,
			&imageURL,
			&product.Stock,
			&product.IsBestseller,
		)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to read products",
			})
			return
		}

		if brand.Valid {
			product.Brand = &brand.String
		}
		if description.Valid {
			product.Description = &description.String
		}
		if imageURL.Valid {
			product.ImageURL = &imageURL.String
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to read products",
		})
		return
	}

	writeJSON(w, http.StatusOK, products)
}