package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

func registerFeedback(mux *http.ServeMux) {
	mux.Handle("GET /wishlist-page", requireCustomerPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/wishlist.html")
	})))
	mux.Handle("GET /api/wishlist", requireCustomer(http.HandlerFunc(listWishlist)))
	mux.HandleFunc("GET /api/products/{id}/reviews", listReviews)
	for _, method := range []string{"PUT", "DELETE"} {
		mux.Handle(method+" /api/wishlist/{id}", requireCustomer(http.HandlerFunc(changeWishlist)))
		mux.Handle(method+" /api/products/{id}/reviews", requireCustomer(http.HandlerFunc(changeReview)))
	}
}

func feedbackError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func feedbackResult(w http.ResponseWriter, data any, err error) {
	if err != nil {
		feedbackError(w, 500, "Could not process request")
		return
	}
	writeJSON(w, 200, data)
}

func feedbackProduct(w http.ResponseWriter, r *http.Request) (uint64, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil || id == 0 {
		feedbackError(w, 400, "Invalid product")
		return 0, false
	}
	var active bool
	err = db.QueryRowContext(r.Context(), "SELECT EXISTS(SELECT 1 FROM products WHERE id=? AND is_active=1)", id).Scan(&active)
	if err != nil {
		feedbackResult(w, nil, err)
		return 0, false
	}
	if !active {
		feedbackError(w, 404, "Product unavailable")
	}
	return id, active
}

func listWishlist(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userContextKey).(User)
	rows, err := db.QueryContext(r.Context(), `SELECT p.id,p.name,p.brand,p.image_url,p.price,p.stock
		FROM wishlist_items wi JOIN products p ON wi.product_id=p.id
		WHERE wi.user_id=? AND p.is_active=1 ORDER BY wi.created_at DESC,p.id DESC`, user.ID)
	if err != nil {
		feedbackResult(w, nil, err)
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var p CartItem
		if err := rows.Scan(&p.ProductID, &p.Name, &p.Brand, &p.ImageURL, &p.Price, &p.Stock); err != nil {
			feedbackResult(w, nil, err)
			return
		}
		items = append(items, map[string]any{"id": p.ProductID, "name": p.Name, "brand": p.Brand,
			"image_url": p.ImageURL, "price": p.Price, "stock": p.Stock})
	}
	feedbackResult(w, items, rows.Err())
}

func changeWishlist(w http.ResponseWriter, r *http.Request) {
	id, ok := feedbackProduct(w, r)
	if !ok {
		return
	}
	user := r.Context().Value(userContextKey).(User)
	query := "DELETE FROM wishlist_items WHERE user_id=? AND product_id=?"
	if r.Method == http.MethodPut {
		query = "INSERT INTO wishlist_items(user_id,product_id) VALUES(?,?) ON DUPLICATE KEY UPDATE product_id=VALUES(product_id)"
	}
	_, err := db.ExecContext(r.Context(), query, user.ID, id)
	feedbackResult(w, map[string]bool{"saved": r.Method == http.MethodPut}, err)
}

func listReviews(w http.ResponseWriter, r *http.Request) {
	id, ok := feedbackProduct(w, r)
	if !ok {
		return
	}
	rows, err := db.QueryContext(r.Context(), `SELECT u.id,u.name,pr.rating,pr.comment,DATE_FORMAT(pr.updated_at,'%d %b %Y')
		FROM product_reviews pr JOIN users u ON u.id=pr.user_id
		WHERE pr.product_id=? ORDER BY pr.updated_at DESC,u.id`, id)
	if err != nil {
		feedbackResult(w, nil, err)
		return
	}
	defer rows.Close()
	reviews := []map[string]any{}
	total := 0
	for rows.Next() {
		var uid uint
		var name, comment, date string
		var rating int
		if err := rows.Scan(&uid, &name, &rating, &comment, &date); err != nil {
			feedbackResult(w, nil, err)
			return
		}
		total += rating
		reviews = append(reviews, map[string]any{"user_id": uid, "name": name, "rating": rating, "comment": comment, "date": date})
	}
	average := 0.0
	if len(reviews) > 0 {
		average = float64(total) / float64(len(reviews))
	}
	feedbackResult(w, map[string]any{"average": average, "count": len(reviews), "reviews": reviews}, rows.Err())
}

type reviewInput struct {
	Rating  int    `json:"rating"`
	Comment string `json:"comment"`
}

func readReview(body io.Reader) (reviewInput, error) {
	var input reviewInput
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
		return input, errors.New("Invalid review format")
	}
	input.Comment = strings.TrimSpace(input.Comment)
	if input.Rating < 1 || input.Rating > 5 || input.Comment == "" || utf8.RuneCountInString(input.Comment) > 1000 {
		return input, errors.New("Choose 1–5 stars and write 1–1000 characters")
	}
	return input, nil
}

func changeReview(w http.ResponseWriter, r *http.Request) {
	id, ok := feedbackProduct(w, r)
	if !ok {
		return
	}
	user := r.Context().Value(userContextKey).(User)
	if r.Method == http.MethodDelete {
		_, err := db.ExecContext(r.Context(), "DELETE FROM product_reviews WHERE user_id=? AND product_id=?", user.ID, id)
		feedbackResult(w, map[string]bool{"deleted": true}, err)
		return
	}
	input, err := readReview(http.MaxBytesReader(w, r.Body, 16384))
	if err != nil {
		feedbackError(w, 400, err.Error())
		return
	}
	_, err = db.ExecContext(r.Context(), `INSERT INTO product_reviews(user_id,product_id,rating,comment)
		VALUES(?,?,?,?) ON DUPLICATE KEY UPDATE rating=VALUES(rating),comment=VALUES(comment)`,
		user.ID, id, input.Rating, input.Comment)
	feedbackResult(w, map[string]bool{"saved": true}, err)
}
