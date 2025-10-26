package controllers

import (
	"database/sql"
	"net/http"
	"ecommerce/models"

	"github.com/labstack/echo/v4"
)

type ProductController struct {
	DB *sql.DB
}

func NewProductController(db *sql.DB) *ProductController {
	return &ProductController{DB: db}
}

// GetProducts retrieves all products
func (pc *ProductController) GetProducts(c echo.Context) error {
	rows, err := pc.DB.Query("SELECT id, name, description, price, image_url, category_id, stock_quantity, created_at FROM products")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		var product models.Product
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.ImageURL,
			&product.CategoryID,
			&product.StockQuantity,
			&product.CreatedAt,
		)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		products = append(products, product)
	}

	return c.JSON(http.StatusOK, products)
}

// GetProduct retrieves a single product by ID
func (pc *ProductController) GetProduct(c echo.Context) error {
	id := c.Param("id")

	var product models.Product
	err := pc.DB.QueryRow(
		"SELECT id, name, description, price, image_url, category_id, stock_quantity, created_at FROM products WHERE id = ?",
		id,
	).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.ImageURL,
		&product.CategoryID,
		&product.StockQuantity,
		&product.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Product not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, product)
}

// GetCategories retrieves all categories
func (pc *ProductController) GetCategories(c echo.Context) error {
	rows, err := pc.DB.Query("SELECT id, name, description FROM categories")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer rows.Close()

	categories := []models.Category{}
	for rows.Next() {
		var category models.Category
		err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Description,
		)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		categories = append(categories, category)
	}

	return c.JSON(http.StatusOK, categories)
}

// GetProductsByCategory retrieves products by category ID
func (pc *ProductController) GetProductsByCategory(c echo.Context) error {
	categoryID := c.Param("categoryId")

	rows, err := pc.DB.Query(
		"SELECT id, name, description, price, image_url, category_id, stock_quantity, created_at FROM products WHERE category_id = ?",
		categoryID,
	)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		var product models.Product
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.ImageURL,
			&product.CategoryID,
			&product.StockQuantity,
			&product.CreatedAt,
		)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		products = append(products, product)
	}

	return c.JSON(http.StatusOK, products)
}

// CreateProduct creates a new product (admin/seller only)
func (pc *ProductController) CreateProduct(c echo.Context) error {
	// TODO: Implement product creation
	return c.JSON(http.StatusNotImplemented, map[string]string{"error": "Not implemented yet"})
}

// UpdateProduct updates an existing product (admin/seller only)
func (pc *ProductController) UpdateProduct(c echo.Context) error {
	// TODO: Implement product update
	return c.JSON(http.StatusNotImplemented, map[string]string{"error": "Not implemented yet"})
}

// DeleteProduct deletes a product (admin/seller only)
func (pc *ProductController) DeleteProduct(c echo.Context) error {
	// TODO: Implement product deletion
	return c.JSON(http.StatusNotImplemented, map[string]string{"error": "Not implemented yet"})
}
