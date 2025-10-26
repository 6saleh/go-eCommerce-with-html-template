package controllers

import (
	"database/sql"
	"net/http"
	"ecommerce/models"

	"github.com/labstack/echo/v4"
)

type OrderController struct {
	DB *sql.DB
}

func NewOrderController(db *sql.DB) *OrderController {
	return &OrderController{DB: db}
}

// GetOrders retrieves all orders for the authenticated user
func (oc *OrderController) GetOrders(c echo.Context) error {
	userID := c.Get("user_id").(int)

	rows, err := oc.DB.Query(`
		SELECT id, user_id, total_amount, status, shipping_address, payment_method, created_at
		FROM orders
		WHERE user_id = ?
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer rows.Close()

	orders := []models.Order{}
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.TotalAmount,
			&order.Status,
			&order.ShippingAddress,
			&order.PaymentMethod,
			&order.CreatedAt,
		)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		orders = append(orders, order)
	}

	return c.JSON(http.StatusOK, orders)
}

// GetOrder retrieves a specific order with its items
func (oc *OrderController) GetOrder(c echo.Context) error {
	userID := c.Get("user_id").(int)
	orderID := c.Param("id")

	// Get order details
	var order models.Order
	err := oc.DB.QueryRow(`
		SELECT id, user_id, total_amount, status, shipping_address, payment_method, created_at
		FROM orders
		WHERE id = ? AND user_id = ?
	`, orderID, userID).Scan(
		&order.ID,
		&order.UserID,
		&order.TotalAmount,
		&order.Status,
		&order.ShippingAddress,
		&order.PaymentMethod,
		&order.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Get order items
	rows, err := oc.DB.Query(`
		SELECT oi.id, oi.product_id, oi.quantity, oi.price,
		       p.name, p.image_url
		FROM order_items oi
		JOIN products p ON oi.product_id = p.id
		WHERE oi.order_id = ?
	`, orderID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer rows.Close()

	orderItems := []models.OrderItem{}
	for rows.Next() {
		var orderItem models.OrderItem
		var productName string
		var productImageURL string

		err := rows.Scan(
			&orderItem.ID,
			&orderItem.ProductID,
			&orderItem.Quantity,
			&orderItem.Price,
			&productName,
			&productImageURL,
		)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		orderItems = append(orderItems, orderItem)
	}

	order.Items = orderItems

	return c.JSON(http.StatusOK, order)
}

// CreateOrder creates a new order from the user's cart
func (oc *OrderController) CreateOrder(c echo.Context) error {
	userID := c.Get("user_id").(int)

	type CreateOrderRequest struct {
		ShippingAddress string `json:"shipping_address" validate:"required"`
		PaymentMethod   string `json:"payment_method" validate:"required"`
	}

	var req CreateOrderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	// Start transaction
	tx, err := oc.DB.Begin()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Get cart items
	rows, err := tx.Query(`
		SELECT ci.product_id, ci.quantity, p.price, p.stock_quantity
		FROM cart_items ci
		JOIN products p ON ci.product_id = p.id
		WHERE ci.user_id = ?
	`, userID)
	if err != nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer rows.Close()

	cartItems := []struct {
		ProductID     int
		Quantity      int
		Price         float64
		StockQuantity int
	}{}

	totalAmount := 0.0
	for rows.Next() {
		var item struct {
			ProductID     int
			Quantity      int
			Price         float64
			StockQuantity int
		}

		err := rows.Scan(
			&item.ProductID,
			&item.Quantity,
			&item.Price,
			&item.StockQuantity,
		)
		if err != nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		// Check if enough stock
		if item.StockQuantity < item.Quantity {
			tx.Rollback()
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Not enough stock for product ID: " + string(rune(item.ProductID)),
			})
		}

		cartItems = append(cartItems, item)
		totalAmount += item.Price * float64(item.Quantity)
	}

	if len(cartItems) == 0 {
		tx.Rollback()
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Cart is empty"})
	}

	// Create order
	result, err := tx.Exec(`
		INSERT INTO orders (user_id, total_amount, status, shipping_address, payment_method)
		VALUES (?, ?, 'pending', ?, ?)
	`, userID, totalAmount, req.ShippingAddress, req.PaymentMethod)
	if err != nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Create order items and update stock
	for _, item := range cartItems {
		// Create order item
		_, err = tx.Exec(`
			INSERT INTO order_items (order_id, product_id, quantity, price)
			VALUES (?, ?, ?, ?)
		`, orderID, item.ProductID, item.Quantity, item.Price)
		if err != nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		// Update stock
		_, err = tx.Exec(`
			UPDATE products SET stock_quantity = stock_quantity - ? WHERE id = ?
		`, item.Quantity, item.ProductID)
		if err != nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
	}

	// Clear cart
	_, err = tx.Exec("DELETE FROM cart_items WHERE user_id = ?", userID)
	if err != nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message":   "Order created successfully",
		"order_id":  orderID,
		"total":     totalAmount,
		"status":    "pending",
	})
}

// CancelOrder cancels an order (only if it's still pending)
func (oc *OrderController) CancelOrder(c echo.Context) error {
	userID := c.Get("user_id").(int)
	orderID := c.Param("id")

	// Start transaction
	tx, err := oc.DB.Begin()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Check if order exists and belongs to user and is pending
	var status string
	err = tx.QueryRow(`
		SELECT status FROM orders WHERE id = ? AND user_id = ?
	`, orderID, userID).Scan(&status)

	if err != nil {
		tx.Rollback()
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	if status != "pending" {
		tx.Rollback()
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Order cannot be cancelled"})
	}

	// Get order items to restore stock
	rows, err := tx.Query(`
		SELECT product_id, quantity FROM order_items WHERE order_id = ?
	`, orderID)
	if err != nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer rows.Close()

	for rows.Next() {
		var productID int
		var quantity int

		err := rows.Scan(&productID, &quantity)
		if err != nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		// Restore stock
		_, err = tx.Exec(`
			UPDATE products SET stock_quantity = stock_quantity + ? WHERE id = ?
		`, quantity, productID)
		if err != nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
	}

	// Update order status
	_, err = tx.Exec(`
		UPDATE orders SET status = 'cancelled' WHERE id = ?
	`, orderID)
	if err != nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Order cancelled successfully"})
}

// GetOrdersForAdmin retrieves all orders (admin only)
func (oc *OrderController) GetOrdersForAdmin(c echo.Context) error {
	rows, err := oc.DB.Query(`
		SELECT o.id, o.user_id, o.total_amount, o.status, o.shipping_address, o.payment_method, o.created_at,
		       u.username
		FROM orders o
		JOIN users u ON o.user_id = u.id
		ORDER BY o.created_at DESC
	`)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer rows.Close()

	orders := []models.OrderWithUser{}
	for rows.Next() {
		var order models.OrderWithUser
		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.TotalAmount,
			&order.Status,
			&order.ShippingAddress,
			&order.PaymentMethod,
			&order.CreatedAt,
			&order.Username,
		)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		orders = append(orders, order)
	}

	return c.JSON(http.StatusOK, orders)
}

// UpdateOrderStatus updates the status of an order (admin only)
func (oc *OrderController) UpdateOrderStatus(c echo.Context) error {
	orderID := c.Param("id")

	type UpdateOrderStatusRequest struct {
		Status string `json:"status" validate:"required,oneof=pending processing shipped delivered cancelled"`
	}

	var req UpdateOrderStatusRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	// Update order status
	result, err := oc.DB.Exec(`
		UPDATE orders SET status = ? WHERE id = ?
	`, req.Status, orderID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	if rowsAffected == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Order status updated successfully"})
}
