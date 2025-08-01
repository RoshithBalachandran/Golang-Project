package controllers

import (
	"car-service/constant"
	"car-service/database"
	"car-service/models"
	"net/http"

	"github.com/gin-gonic/gin"
)
//to get the assign service by staff
func AssignedService(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized access"})
		return
	}

	// Verify the user
	var user models.Users
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	if user.Role != constant.Staff {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access restricted to service staff"})
		return
	}

	// Fetch assigned bookings
	var bookings []models.Booking
	if err := database.DB.
		Where("staff_id = ?", user.ID).
		Preload("User").
		Preload("Car").
		Order("created_at DESC").
		Find(&bookings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch assigned bookings"})
		return
	}

	// Build response
	var result []gin.H
	for _, booking := range bookings {
		result = append(result, gin.H{
			"booking_id":      booking.ID,
			"user_id":         booking.User.ID,
			"user_name":       booking.User.FirstName,
			"last_name":       booking.User.LastName,
			"phone_number":    booking.User.PhoneNumber,
			"email":           booking.User.Email,
			"address":         booking.User.Address,
			"car_id":          booking.Car.ID,
			"car_brand":       booking.Car.Brand,
			"car_name":        booking.Car.Name,
			"fuel_type":       booking.Car.Fuel_type,
			"image":           booking.Car.Image,
			"vehicle_number":  booking.VehicleNumber,
			"kilometers":      booking.Kilometers,
			"status":          booking.Status,
			"starting_time":   booking.StartingTime,
			"created_at":      booking.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Assigned bookings fetched successfully",
		"bookings": result,
	})
}
