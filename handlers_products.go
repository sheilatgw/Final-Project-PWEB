package main

import (
	"database/sql"
	"net/http"
	"strconv"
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

	if categoryID := r.URL.Query().Get("category_id"); categoryID != "" {
		query += ` AND category_id = ?`
		args = append(args, categoryID)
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

func adminProductsHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT
			id, category_id, name, brand, slug,
			description, price, image_url, stock,
			is_bestseller, is_active
		FROM products
		ORDER BY created_at DESC
	`)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch products",
		})
		return
	}
	defer rows.Close()

	type AdminProduct struct {
		Product
		IsActive bool `json:"is_active"`
	}

	products := []AdminProduct{}

	for rows.Next() {
		var product AdminProduct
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
			&product.IsActive,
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

type ProductRequest struct {
	CategoryID   uint64  `json:"category_id"`
	Name         string  `json:"name"`
	Brand        *string `json:"brand"`
	Slug         string  `json:"slug"`
	Description  *string `json:"description"`
	Price        float64 `json:"price"`
	ImageURL     *string `json:"image_url"`
	Stock        uint64  `json:"stock"`
	IsBestseller bool    `json:"is_bestseller"`
	IsActive     bool    `json:"is_active"`
}

func parseAdminProductID(r *http.Request) (uint64, error) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, err
	}

	if id == 0 {
		return 0, strconv.ErrSyntax
	}

	return id, nil
}

func validateProductRequest(product ProductRequest) bool {
	return product.CategoryID > 0 &&
		product.Name != "" &&
		product.Slug != "" &&
		product.Price >= 0
}

func createAdminProductHandler(w http.ResponseWriter, r *http.Request) {
	var product ProductRequest

	if err := decodeJSON(r, &product); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	if !validateProductRequest(product) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Category, name, slug, and a valid price are required",
		})
		return
	}

	result, err := db.Exec(`
		INSERT INTO products (
			category_id, name, brand, slug, description,
			price, image_url, stock, is_bestseller, is_active
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, TRUE)
	`,
		product.CategoryID,
		product.Name,
		product.Brand,
		product.Slug,
		product.Description,
		product.Price,
		product.ImageURL,
		product.Stock,
		product.IsBestseller,
	)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to create product. Check category ID and slug uniqueness.",
		})
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve product ID",
		})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "Product created successfully",
		"id":      id,
	})
}

func updateAdminProductHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseAdminProductID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid product ID",
		})
		return
	}

	var product ProductRequest

	if err := decodeJSON(r, &product); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	if !validateProductRequest(product) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Category, name, slug, and a valid price are required",
		})
		return
	}

	result, err := db.Exec(`
		UPDATE products
		SET
			category_id = ?,
			name = ?,
			brand = ?,
			slug = ?,
			description = ?,
			price = ?,
			image_url = ?,
			stock = ?,
			is_bestseller = ?,
			is_active = ?
		WHERE id = ?
	`,
		product.CategoryID,
		product.Name,
		product.Brand,
		product.Slug,
		product.Description,
		product.Price,
		product.ImageURL,
		product.Stock,
		product.IsBestseller,
		product.IsActive,
		id,
	)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to update product. Check category ID and slug uniqueness.",
		})
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to verify product update",
		})
		return
	}

	if affected == 0 {
		var exists bool
		err := db.QueryRow(
			"SELECT EXISTS(SELECT 1 FROM products WHERE id = ?)",
			id,
		).Scan(&exists)

		if err != nil || !exists {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "Product not found",
			})
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Product updated successfully",
	})
}

func deleteAdminProductHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseAdminProductID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid product ID",
		})
		return
	}

	result, err := db.Exec(`
		UPDATE products
		SET is_active = FALSE
		WHERE id = ? AND is_active = TRUE
	`, id)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to delete product",
		})
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to verify product deletion",
		})
		return
	}

	if affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "Active product not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Product deleted successfully",
	})
}

func adminCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT id, name
		FROM categories
		ORDER BY name ASC
	`)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch categories",
		})
		return
	}
	defer rows.Close()

	type Category struct {
		ID   uint64 `json:"id"`
		Name string `json:"name"`
	}

	categories := []Category{}

	for rows.Next() {
		var category Category

		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to read categories",
			})
			return
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to read categories",
		})
		return
	}

	writeJSON(w, http.StatusOK, categories)
}

func categoriesHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT id, name
		FROM categories
		ORDER BY name ASC
	`)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch categories",
		})
		return
	}
	defer rows.Close()

	type Category struct {
		ID   uint64 `json:"id"`
		Name string `json:"name"`
	}

	categories := []Category{}

	for rows.Next() {
		var category Category

		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to read categories",
			})
			return
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to read categories",
		})
		return
	}

	writeJSON(w, http.StatusOK, categories)
}

func productDetailHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)

	if err != nil || id == 0 {
		http.NotFound(w, r)
		return
	}

	var product Product
	var brand, description, imageURL sql.NullString

	err = db.QueryRow(`
		SELECT
			id, category_id, name, brand, slug,
			description, price, image_url, stock, is_bestseller
		FROM products
		WHERE id = ? AND is_active = TRUE
	`, id).Scan(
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

	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch product",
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

	writeJSON(w, http.StatusOK, product)
}