package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/csrf"
	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file:", err)
	}

	sessionSecret := os.Getenv("SESSION_SECRET")
	if sessionSecret == "" {
		log.Fatal("SESSION_SECRET environment variable is required")
	}

	sessionStore = sessions.NewCookieStore([]byte(sessionSecret))

	csrfSecret := os.Getenv("CSRF_SECRET")
	if len(csrfSecret) < 32 {
		log.Fatal("CSRF_SECRET must be at least 32 bytes")
	}

	sessionStore.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400,
		HttpOnly: true,
		Secure:   os.Getenv("COOKIE_SECURE") == "true",
		SameSite: http.SameSiteLaxMode,
	}

	connectDatabase()
	defer db.Close()

	if os.Getenv("SEED_ADMIN") == "true" {
		seedAdmin()
	}

	mux := http.NewServeMux()
	registerFeedback(mux)

	mux.HandleFunc("POST /auth/register", registerHandler)
	mux.HandleFunc("POST /auth/login", loginHandler)
	mux.Handle("POST /auth/logout", requireAuth(http.HandlerFunc(logoutHandler)))
	mux.Handle("GET /auth/me", requireAuth(http.HandlerFunc(meHandler)))

	mux.Handle("GET /users", requireAdmin(http.HandlerFunc(getUsersListHandler)))
	mux.Handle("GET /users/{id}", requireAdmin(http.HandlerFunc(getUserHandler)))

	mux.HandleFunc("GET /products", productsHandler)
	mux.HandleFunc("GET /categories", categoriesHandler)
	mux.HandleFunc("GET /api/products/{id}", productDetailHandler)

	mux.Handle("GET /cart", requireCustomer(http.HandlerFunc(getCartHandler)))
	mux.Handle("POST /cart/items", requireCustomer(http.HandlerFunc(addCartItemHandler)))
	mux.Handle("PATCH /cart/items/{id}", requireCustomer(http.HandlerFunc(updateCartItemHandler)))
	mux.Handle("DELETE /cart/items/{id}", requireCustomer(http.HandlerFunc(deleteCartItemHandler)))

	mux.Handle("POST /orders", requireCustomer(http.HandlerFunc(createOrderHandler)))
	mux.Handle("GET /orders", requireCustomer(http.HandlerFunc(getOrdersHandler)))
	mux.Handle("GET /orders/{id}", requireCustomer(http.HandlerFunc(getOrderDetailHandler)))

	mux.Handle("GET /admin/products", requireAdmin(http.HandlerFunc(adminProductsHandler)))
	mux.Handle("POST /admin/products", requireAdmin(http.HandlerFunc(createAdminProductHandler)))
	mux.Handle("PUT /admin/products/{id}", requireAdmin(http.HandlerFunc(updateAdminProductHandler)))
	mux.Handle("DELETE /admin/products/{id}", requireAdmin(http.HandlerFunc(deleteAdminProductHandler)))

	mux.Handle("GET /admin/categories", requireAdmin(http.HandlerFunc(adminCategoriesHandler)))
	mux.Handle("GET /admin/orders", requireAdmin(http.HandlerFunc(adminOrdersHandler)))
	mux.Handle("GET /admin/orders/{id}", requireAdmin(http.HandlerFunc(adminOrderDetailHandler)))
	mux.Handle("PATCH /admin/orders/{id}/status", requireAdmin(http.HandlerFunc(updateAdminOrderStatusHandler)))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/index.html")
	})

	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/login.html")
	})
	mux.HandleFunc("GET /register", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/register.html")
	})

	mux.Handle("GET /admin", requireAdminPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/admin.html")
	})))

	mux.HandleFunc("GET /products/{id}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/product-detail.html")
	})
	mux.HandleFunc("GET /category/{slug}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/category.html")
	})

	mux.Handle("GET /cart-page", requireCustomerPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/cart.html")
	})))

	mux.Handle("GET /checkout-page", requireCustomerPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/checkout.html")
	})))

	mux.Handle("GET /payment-page", requireCustomerPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/payment.html")
	})))

	mux.Handle("GET /orders-page", requireCustomerPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/orders.html")
	})))

	mux.Handle("GET /order-detail", requireCustomerPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/order-detail.html")
	})))

	mux.Handle("GET /order-success", requireCustomerPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/order-success.html")
	})))

	mux.Handle("GET /admin/products-page", requireAdminPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/admin-products.html")
	})))

	mux.Handle("GET /admin/orders-page", requireAdminPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/admin-orders.html")
	})))

	mux.Handle("/static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("static")),
	))

	mux.HandleFunc("GET /csrf-token", csrfTokenHandler)

	log.Println("Server is running on :8080")

	csrfMiddleware := csrf.Protect(
		[]byte(csrfSecret),
		csrf.Secure(os.Getenv("COOKIE_SECURE") == "true"),
		csrf.Path("/"),
		csrf.SameSite(csrf.SameSiteLaxMode),
		csrf.TrustedOrigins([]string{"localhost:8080"}),
	)

	handler := securityHeaders(csrfMiddleware(mux))

	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
