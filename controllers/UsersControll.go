package controllers

import (
	"car-service/constant"
	"car-service/database"
	"car-service/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// get all users
func GetAllUsers(c *gin.Context) {
	var users []models.Users

	if err := database.DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}

	c.JSON(http.StatusOK, users)
}

// add new users
func AddnewUser(c *gin.Context) {
	var newUser models.Users

	// input
	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// Check user email already exists
	var existingUser models.Users
	if err := database.DB.Where("email = ?", newUser.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "User with this email already exists"})
		return
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newUser.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Password hashing failed"})
		return
	}
	newUser.Password = string(hashedPassword)
	newUser.Role = constant.User // Set default role to 'user' if admin is adding

	// Save user to DB
	if err := database.DB.Create(&newUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// Return created user (excluding password)
	c.JSON(http.StatusCreated, gin.H{
		"message": "New user created successfully",
		"user": gin.H{
			"id":           newUser.ID,
			"first_name":   newUser.FirstName,
			"last_name":    newUser.LastName,
			"email":        newUser.Email,
			"phone_number": newUser.PhoneNumber,
			"address":      newUser.Address,
			"role":         newUser.Role,
		},
	})
}

// update users
func UpdateuserAdmin(c *gin.Context) {
	id := c.Param("id")

	var user models.Users

	// Find user by ID
	if err := database.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var updatedData models.UpdateProfile
	if err := c.ShouldBindJSON(&updatedData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// Update fields if present
	if updatedData.FirstName != "" {
		user.FirstName = updatedData.FirstName
	}
	if updatedData.LastName != "" {
		user.LastName = updatedData.LastName
	}
	if updatedData.PhoneNumber != "" {
		user.PhoneNumber = updatedData.PhoneNumber
	}
	if updatedData.Address != "" {
		user.Address = updatedData.Address
	}

	if updatedData.Email != "" && updatedData.Email != user.Email {
		var existing models.Users
		if err := database.DB.Where("email = ?", updatedData.Email).First(&existing).Error; err == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Email already in use"})
			return
		}
		user.Email = updatedData.Email
	}

	// Save changes
	if err := database.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User updated successfully"})
}

// delete user
func DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var user models.Users
	if err := database.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	
	if err := database.DB.Delete(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}
