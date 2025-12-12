package main

import (
	"html/template"
	"io"
	"log"
	"net/http"
	"ecommerce/controllers"
	"ecommerce/database"
	authMiddleware "ecommerce/middleware"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
)

// TemplateRenderer is a custom renderer for Echo
type TemplateRenderer struct {
	templates *template.Template
}

func (t *TemplateRenderer) Render(w io.Writer, name string, data interface{}, c echo.Context) error {
	return t.templates.ExecuteTemplate(w, name, data)
}

func main() {
	// Initialize database
	database.InitDB()
	database.CreateTables()

	// Initialize Echo
	e := echo.New()

	// Middleware
	e.Use(echoMiddleware.Logger())
	e.Use(echoMiddleware.Recover())

	// Template renderer
	renderer := &TemplateRenderer{
		templates: template.Must(template.ParseGlob("views/*.html")),
	}
	e.Renderer = renderer

	// Serve static files
	e.Static("/static", "static")

	// Initialize controllers
	userController := controllers.NewUserController(database.DB)
	productController := controllers.NewProductController(database.DB)
	cartController := controllers.NewCartController(database.DB)
	orderController := controllers.NewOrderController(database.DB)

	// Routes
	e.GET("/", func(c echo.Context) error {
		return c.Render(http.StatusOK, "index.html", map[string]interface{}{
			"title": "متجر إلكتروني",
		})
	})

	// Authentication routes
	e.GET("/login", func(c echo.Context) error {
		return c.Render(http.StatusOK, "login.html", map[string]interface{}{
			"title": "تسجيل الدخول",
		})
	})

	e.GET("/register", func(c echo.Context) error {
		return c.Render(http.StatusOK, "register.html", map[string]interface{}{
			"title": "إنشاء حساب",
		})
	})

	// Product routes
	e.GET("/products", func(c echo.Context) error {
		return c.Render(http.StatusOK, "products.html", map[string]interface{}{
			"title": "المنتجات",
		})
	})

	e.GET("/products/:id", func(c echo.Context) error {
		return c.Render(http.StatusOK, "product-details.html", map[string]interface{}{
			"title": "تفاصيل المنتج",
		})
	})

	e.GET("/categories", func(c echo.Context) error {
		return c.Render(http.StatusOK, "categories.html", map[string]interface{}{
			"title": "الفئات",
		})
	})

	e.GET("/categories/:categoryId/products", func(c echo.Context) error {
		return c.Render(http.StatusOK, "products.html", map[string]interface{}{
			"title": "المنتجات",
		})
	})

	e.GET("/cart", func(c echo.Context) error {
		return c.Render(http.StatusOK, "cart.html", map[string]interface{}{
			"title": "سلة التسوق",
		})
	})

	e.GET("/orders", func(c echo.Context) error {
		return c.Render(http.StatusOK, "orders.html", map[string]interface{}{
			"title": "طلباتي",
		})
	})

	e.GET("/profile", func(c echo.Context) error {
		return c.Render(http.StatusOK, "profile.html", map[string]interface{}{
			"title": "الملف الشخصي",
		})
	})

	// API routes
	api := e.Group("/api")
	api.POST("/register", userController.Register)
	api.POST("/login", userController.Login)

	// Product API routes
	api.GET("/products", productController.GetProducts)
	api.GET("/products/:id", productController.GetProduct)
	api.GET("/categories", productController.GetCategories)
	api.GET("/categories/:categoryId/products", productController.GetProductsByCategory)

	// Cart API routes
	cartAPI := api.Group("/cart")
	cartAPI.Use(authMiddleware.IsAuthenticated)
	cartAPI.GET("", cartController.GetCartItems)
	cartAPI.POST("", cartController.AddToCart)
	cartAPI.PUT("/:id", cartController.UpdateCartItem)
	cartAPI.DELETE("/:id", cartController.RemoveFromCart)
	cartAPI.DELETE("", cartController.ClearCart)

	// Order API routes
	orderAPI := api.Group("/orders")
	orderAPI.Use(authMiddleware.IsAuthenticated)
	orderAPI.GET("", orderController.GetOrders)
	orderAPI.GET("/:id", orderController.GetOrder)
	orderAPI.POST("", orderController.CreateOrder)
	orderAPI.PUT("/:id/cancel", orderController.CancelOrder)

	// Protected routes
	protected := api.Group("")
	protected.Use(authMiddleware.IsAuthenticated)
	protected.GET("/profile", userController.Profile)
	protected.PUT("/profile", userController.UpdateProfile)
	protected.PUT("/password", userController.ChangePassword)
	protected.DELETE("/profile", userController.DeleteAccount)

	// Seller/Admin routes
	seller := api.Group("")
	seller.Use(authMiddleware.IsSeller)
	seller.POST("/products", productController.CreateProduct)
	seller.PUT("/products/:id", productController.UpdateProduct)
	seller.DELETE("/products/:id", productController.DeleteProduct)

	// Admin routes
	admin := api.Group("")
	admin.Use(authMiddleware.IsAdmin)
	admin.GET("/admin/orders", orderController.GetOrdersForAdmin)
	admin.PUT("/orders/:id/status", orderController.UpdateOrderStatus)

	// Start server
	log.Println("Server started on :8080")
	e.Logger.Fatal(e.Start(":8080"))
}
