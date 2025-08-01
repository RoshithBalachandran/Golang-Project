package controllers

import (
	"car-service/database"
	"car-service/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

//Admin profile
func AdminProfile(c *gin.Context) {
	userID, ok := c.Get("user_id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id not found in context"})
		return
	}

	adminID, ok := userID.(uint)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is not of type uint"})
		return
	}

	var data models.Users
	if err := database.DB.First(&data, adminID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Admin not found"})
		return
	}
c.JSON(http.StatusOK, gin.H{
    "id":          data.ID,
    "first_name":  data.FirstName,
    "last_name":   data.LastName,
    "email":       data.Email,
    "role":        data.Role,
    "phone_number": data.PhoneNumber,  
    "address":      data.Address,      	
    "created_at":  data.CreatedAt.Format("2006-01-02 15:04:05"),
})
}

//admin profile updates
func AdminProfileupdates(c *gin.Context) {
	// Get user ID from context (set by middleware)
	idInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Admin ID not found in context"})
		return
	}

	// Assert the ID is of type uint
	adminID, ok := idInterface.(uint)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid admin ID type"})
		return
	}

	// Fetch the admin from DB
	var admin models.Users
	if err := database.DB.First(&admin, adminID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Admin not found"})
		return
	}

	// Bind request body into the input DTO
	var input models.UpdateProfile
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input format"})
		return
	}

	// Update only the allowed fields
	if input.FirstName != "" {
		admin.FirstName = input.FirstName
	}
	if input.LastName != "" {
		admin.LastName = input.LastName
	}
	if input.PhoneNumber != "" {
		admin.PhoneNumber = input.PhoneNumber
	}
	if input.Address != "" {
		admin.Address = input.Address
	}

	if input.Email != "" {
	admin.Email = input.Email
}


	// Save updated admin
	if err := database.DB.Save(&admin).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update admin profile"})
		return
	}

	// Success response
	c.JSON(http.StatusOK, gin.H{
		"message": "Admin profile updated successfully",
		"admin":   admin,
	})
}