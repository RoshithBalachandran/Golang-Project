package controllers

import (
	"car-service/constant"
	"car-service/database"
	"car-service/models"
	"car-service/tokens"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// registration / signin
func Registeration(c *gin.Context) {
	var input struct {
		FirstName   string `json:"first_name" binding:"required"`
		LastName    string `json:"last_name" binding:"required"`
		PhoneNumber string `json:"phone_number" binding:"required"`
		Email       string `json:"email" binding:"required,email"`
		Address     string `json:"address" binding:"required"`
		Password    string `json:"password" binding:"required"`
	}

	// Validate input
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// Create user record
	user := models.Users{
		FirstName:   input.FirstName,
		LastName:    input.LastName,
		PhoneNumber: input.PhoneNumber,
		Email:       input.Email,
		Address:     input.Address,
		Password:    string(hashedPassword),
		Role:        constant.User,
	}
	//to veryfy the users
	var existingUser models.Users
	if err := database.DB.
		Where("phone_number = ? OR email = ?", input.PhoneNumber, input.Email).
		First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User with this phone number or email already exists"})
		return
	}
	// Save user
	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Registration successful",
		"user": gin.H{
			"first_name":   user.FirstName,
			"last_name":    user.LastName,
			"address":      user.Address,
			"email":        user.Email,
			"phone_number": user.PhoneNumber,
			"role":         user.Role,
		},
	})
}

// login section and compare user input data
func Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.Users
	if err := database.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	accessToken, err := tokens.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate access token"})
		return
	}

	refreshToken, err := tokens.GenerateRefreshToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate refresh token"})
		return
	}

	database.DB.Create(&models.RefreshToken{ UserID: user.ID, Token: refreshToken})

	c.JSON(http.StatusOK, gin.H{
		"message":       "Login successful",
		"user_id":       user.ID,
		"user":          user.FirstName,
		"role":          user.Role,
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}


// home page to show service
func Home(c *gin.Context) {
	var cars []models.Cars

	if err := database.DB.Find(&cars).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to get cars",
		})
		return
	}

	// Convert to response DTOs
	var response []models.CarResponse
	for _, car := range cars {
		response = append(response, models.CarResponse{
			ID:       car.ID,
			Brand:    car.Brand,
			Name:     car.Name,
			FuelType: car.Fuel_type,
			Image:    car.Image,
		})
	}
	// Send clean response
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Cars retrieved successfully",
		"data":    response,
	})
}

// logout admin/staff /user
func LogoutUserOrAdmin(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")

	if !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Authorization header missing"})
		return
	}

	tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	fmt.Println("Extracted Token:", tokenString)

	var token models.RefreshToken
	err := database.DB.Where("token = ?", tokenString).First(&token).Error
	if err != nil {
		fmt.Println("Token not found:", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
		return
	}

	if err := database.DB.Delete(&token).Error; err != nil {
		fmt.Println("Error deleting token:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to logout"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Logout successful"})
}
