package controllers

import (
	"database/sql"
	"ecommerce/models"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

type UserController struct {
	db *sql.DB
}

func NewUserController(db *sql.DB) *UserController {
	return &UserController{db: db}
}

// Register handles user registration
func (uc *UserController) Register(c echo.Context) error {
	username := c.FormValue("username")
	email := c.FormValue("email")
	password := c.FormValue("password")
	role := c.FormValue("role")

	// Default role is "customer" if not specified
	if role == "" {
		role = "customer"
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to hash password"})
	}

	// Insert user into database
	var userID int
	err = uc.db.QueryRow(
		"INSERT INTO users (username, email, password, role) VALUES (?, ?, ?, ?) RETURNING id",
		username, email, hashedPassword, role,
	).Scan(&userID)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create user"})
	}

	// Generate JWT token
	token, err := generateJWT(userID, username, role)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to generate token"})
	}

	user := models.User{
		ID:        userID,
		Username:  username,
		Email:     email,
		Role:      role,
		CreatedAt: time.Now(),
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Registration successful",
		"user":    user,
		"token":   token,
	})
}

// Login handles user authentication
func (uc *UserController) Login(c echo.Context) error {
	email := c.FormValue("email")
	password := c.FormValue("password")

	var user models.User
	var hashedPassword string

	// Get user from database
	err := uc.db.QueryRow(
		"SELECT id, username, email, password, role, created_at FROM users WHERE email = ?",
		email,
	).Scan(&user.ID, &user.Username, &user.Email, &hashedPassword, &user.Role, &user.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid credentials"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Database error"})
	}

	// Compare password
	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid credentials"})
	}

	// Generate JWT token
	token, err := generateJWT(user.ID, user.Username, user.Role)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to generate token"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Login successful",
		"user":    user,
		"token":   token,
	})
}

// Profile retrieves user profile
func (uc *UserController) Profile(c echo.Context) error {
	userID := c.Get("user_id").(int)

	var user models.User
	err := uc.db.QueryRow(
		"SELECT id, username, email, role, address, phone, created_at FROM users WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Username, &user.Email, &user.Role, &user.Address, &user.Phone, &user.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Database error"})
	}

	return c.JSON(http.StatusOK, user)
}

// UpdateProfile updates user profile
func (uc *UserController) UpdateProfile(c echo.Context) error {
	userID := c.Get("user_id").(int)

	username := c.FormValue("username")
	email := c.FormValue("email")
	address := c.FormValue("address")
	phone := c.FormValue("phone")

	_, err := uc.db.Exec(
		"UPDATE users SET username = ?, email = ?, address = ?, phone = ? WHERE id = ?",
		username, email, address, phone, userID,
	)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update profile"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Profile updated successfully"})
}

// ChangePassword changes user password
func (uc *UserController) ChangePassword(c echo.Context) error {
	userID := c.Get("user_id").(int)

	currentPassword := c.FormValue("current_password")
	newPassword := c.FormValue("new_password")

	// Get current password hash
	var passwordHash string
	err := uc.db.QueryRow("SELECT password FROM users WHERE id = ?", userID).Scan(&passwordHash)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Database error"})
	}

	// Verify current password
	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(currentPassword))
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Current password is incorrect"})
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to hash password"})
	}

	// Update password
	_, err = uc.db.Exec("UPDATE users SET password = ? WHERE id = ?", string(hashedPassword), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update password"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Password changed successfully"})
}

// DeleteAccount deletes user account
func (uc *UserController) DeleteAccount(c echo.Context) error {
	userID := c.Get("user_id").(int)

	_, err := uc.db.Exec("DELETE FROM users WHERE id = ?", userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete account"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Account deleted successfully"})
}

// JWT secret key - should be moved to environment variables in production
var jwtSecret = []byte("your-secret-key")

// generateJWT creates a new JWT token
func generateJWT(userID int, username, role string) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)

	claims := token.Claims.(jwt.MapClaims)
	claims["user_id"] = userID
	claims["username"] = username
	claims["role"] = role
	claims["exp"] = time.Now().Add(time.Hour * 24).Unix() // Token expires in 24 hours

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
