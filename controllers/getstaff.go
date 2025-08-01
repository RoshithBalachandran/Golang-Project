package controllers

import (
	"car-service/constant"
	"car-service/database"
	"car-service/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

//Get All staff
func GetStaff(c *gin.Context) {
	var staff []models.Users

	if err := database.DB.Where("role=?", constant.Staff).Find(&staff).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get staffs"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"staff": staff})
}


//Add new staff by admin
func AddnewStaff(c *gin.Context) {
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
	newUser.Role = constant.Staff 

	// Save user to DB
	if err := database.DB.Create(&newUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// Return created user (excluding password)
	c.JSON(http.StatusCreated, gin.H{
		"message": "New staff created successfully",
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
