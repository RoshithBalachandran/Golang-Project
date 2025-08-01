package controllers

import (
	"car-service/database"
	"car-service/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

//staff profile
func StaffProfile(c *gin.Context) {
	staff, exist := c.MustGet("user_id").(uint)

	if !exist {
		c.JSON(http.StatusNotFound, gin.H{"Error": "staff ID not found"})
		return
	}
	var data models.Users
	if err := database.DB.First(&data, staff).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error": "Staff not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ID":         data.ID,
		"Created_At": data.CreatedAt,
		"First_name": data.FirstName,
		"Email":      data.Email,
		"password":   data.Password,
		"Role":       data.Role})
}

func ProfileUpdateStaff(c *gin.Context) {
	staffID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized access"})
		return
	}

	var existing models.Users
	if err := database.DB.First(&existing, staffID.(uint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Staff not found"})
		return
	}

	var updateData models.UpdateProfile
	if err := c.ShouldBindJSON(&updateData); err != nil {
	log.Println("Bind error:", err)
	c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
	return
}


	// Update only non-empty fields
	if updateData.FirstName != "" {
		existing.FirstName = updateData.FirstName
	}
	if updateData.LastName != "" {
		existing.LastName = updateData.LastName
	}
	if updateData.PhoneNumber != "" {
		existing.PhoneNumber = updateData.PhoneNumber
	}
	if updateData.Email != "" {
		existing.Email = updateData.Email
	}
	if updateData.Address != "" {
		existing.Address = updateData.Address
	}

	if err := database.DB.Save(&existing).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Staff profile updated successfully", "staff": existing})
}
