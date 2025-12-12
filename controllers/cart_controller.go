package controllers

import (
	"database/sql"
	"net/http"
	"ecommerce/models"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type CartController struct {
	DB        *sql.DB
	validator *validator.Validate
}

func NewCartController(db *sql.DB) *CartController {
	return &CartController{
		DB:        db,
		validator: validator.New(),
	}
}

// GetCartItems retrieves all items in the user's cart
func (cc *CartController) GetCartItems(c echo.Context) error {
	userID := c.Get("user_id").(int)

	rows, err := cc.DB.Query(`
		SELECT ci.id, ci.product_id, ci.quantity, ci.created_at,
		       p.name, p.description, p.price, p.image_url, p.stock_quantity
		FROM cart_items ci
		JOIN products p ON ci.product_id = p.id
		WHERE ci.user_id = ?
	`, userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer rows.Close()

	cartItems := []models.CartItem{}
	for rows.Next() {
		var cartItem models.CartItem
		var product models.Product

		err := rows.Scan(
			&cartItem.ID,
			&cartItem.ProductID,
			&cartItem.Quantity,
			&cartItem.CreatedAt,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.ImageURL,
			&product.StockQuantity,
		)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		cartItem.Product = product
		cartItems = append(cartItems, cartItem)
	}

	return c.JSON(http.StatusOK, cartItems)
}

// AddToCart adds a product to the user's cart
func (cc *CartController) AddToCart(c echo.Context) error {
	userID := c.Get("user_id").(int)

	type AddToCartRequest struct {
		ProductID int `json:"product_id" validate:"required"`
		Quantity  int `json:"quantity" validate:"required,min=1"`
	}

	var req AddToCartRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	// Validate request
	if err := cc.validator.Struct(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	// Check if product exists and has enough stock
	var stockQuantity int
	err := cc.DB.QueryRow("SELECT stock_quantity FROM products WHERE id = ?", req.ProductID).Scan(&stockQuantity)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Product not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	if stockQuantity < req.Quantity {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Not enough stock"})
	}

	// Check if item already in cart
	var cartItemID int
	err = cc.DB.QueryRow(
		"SELECT id FROM cart_items WHERE user_id = ? AND product_id = ?",
		userID, req.ProductID,
	).Scan(&cartItemID)

	if err == nil {
		// Item already in cart, update quantity
		_, err = cc.DB.Exec(
			"UPDATE cart_items SET quantity = quantity + ? WHERE id = ?",
			req.Quantity, cartItemID,
		)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
	} else if err == sql.ErrNoRows {
		// Item not in cart, add new item
		_, err = cc.DB.Exec(
			"INSERT INTO cart_items (user_id, product_id, quantity) VALUES (?, ?, ?)",
			userID, req.ProductID, req.Quantity,
		)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
	} else {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Product added to cart successfully"})
}

// UpdateCartItem updates the quantity of an item in the cart
func (cc *CartController) UpdateCartItem(c echo.Context) error {
	userID := c.Get("user_id").(int)
	cartItemID := c.Param("id")

	type UpdateCartItemRequest struct {
		Quantity int `json:"quantity" validate:"required,min=1"`
	}

	var req UpdateCartItemRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	// Check if cart item belongs to user
	var productID int
	err := cc.DB.QueryRow(
		"SELECT product_id FROM cart_items WHERE id = ? AND user_id = ?",
		cartItemID, userID,
	).Scan(&productID)

	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Cart item not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Check if product has enough stock
	var stockQuantity int
	err = cc.DB.QueryRow("SELECT stock_quantity FROM products WHERE id = ?", productID).Scan(&stockQuantity)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	if stockQuantity < req.Quantity {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Not enough stock"})
	}

	// Update cart item
	_, err = cc.DB.Exec(
		"UPDATE cart_items SET quantity = ? WHERE id = ?",
		req.Quantity, cartItemID,
	)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Cart item updated successfully"})
}

// RemoveFromCart removes an item from the user's cart
func (cc *CartController) RemoveFromCart(c echo.Context) error {
	userID := c.Get("user_id").(int)
	cartItemID := c.Param("id")

	// Delete cart item
	result, err := cc.DB.Exec(
		"DELETE FROM cart_items WHERE id = ? AND user_id = ?",
		cartItemID, userID,
	)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	if rowsAffected == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Cart item not found"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Cart item removed successfully"})
}

// ClearCart removes all items from the user's cart
func (cc *CartController) ClearCart(c echo.Context) error {
	userID := c.Get("user_id").(int)

	_, err := cc.DB.Exec("DELETE FROM cart_items WHERE user_id = ?", userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Cart cleared successfully"})
}
