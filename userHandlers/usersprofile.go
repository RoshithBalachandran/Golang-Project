package userhandlers

import (
	"car-service/database"
	"car-service/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// profile users with user_id
func Profile(c *gin.Context) {
	userRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "User ID not found in context"})
		return
	}

	userId, ok := userRaw.(uint)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var user models.Users
	if err := database.DB.First(&user, userId).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"First_Name":   user.FirstName,
		"Last_Name":    user.LastName,
		"Email":        user.Email,
		"Phone_Number": user.PhoneNumber,
		"Address":      user.Address,
	})
}
//profile update users
func ProfileUpdate(c *gin.Context) {
	id, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID not found in context"})
		return
	}

	var user models.Users
	if err := database.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var update models.UpdateProfile
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}


	// Step 5: Update other fields only if provided
	if update.FirstName != "" {
		user.FirstName = update.FirstName
	}
	if update.LastName != "" {
		user.LastName = update.LastName
	}
	if update.PhoneNumber != "" {
		user.PhoneNumber = update.PhoneNumber
	}
	if update.Address != "" {
		user.Address = update.Address
	}
	if update.Email !=""{
		user.Email=update.Email
	}

	// Step 6: Save changes
	if err := database.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	// Step 7: Respond success
	c.JSON(http.StatusOK, gin.H{"message": "Profile updated successfully"})
}
