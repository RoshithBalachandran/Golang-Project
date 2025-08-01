package userhandlers

import (
	"car-service/database"
	"car-service/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// BookingHandler handles user booking requests
func BookingHandler(c *gin.Context) {
	carIDParam := c.Param("id")
	carID, err := strconv.Atoi(carIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid car ID"})
		return
	}

	var car models.Cars
	if err := database.DB.First(&car, carID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Car not found"})
		return
	}

	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	userID := userIDRaw.(uint)

	var input models.BookingRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Prevent duplicate booking for same user, car, and date
	var existing models.Booking
	if err := database.DB.
		Where("user_id = ? AND car_id = ?", userID, carID).
		First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "You already booked this car on the selected date"})
		return
	}

	// Create new booking
	booking := models.Booking{
		User_ID:       userID,
		CarID:         car.ID,
		VehicleNumber: input.VehicleNumber,
		Kilometers:    input.Kilometers,
		FuelType:      input.FuelType,
		Image:         input.Image,
		BookingTime:   time.Now(),
		Date:          time.Now(),
		Status:        "Pending",
		StartingTime:  nil,
		EndingTime:    nil,
	}

	if err := database.DB.Create(&booking).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create booking"})
		return
	}

	// Responce
	c.JSON(http.StatusOK, gin.H{
		"message": "Booking successful. Please arrive tomorrow after 9 AM.",
		"booking": gin.H{
			"id":             booking.ID,
			"user_id":        booking.User_ID,
			"car_id":         booking.CarID,
			"car_brand":      car.Brand,
			"car_name":       car.Name,
			"vehicle_number": booking.VehicleNumber,
			"kilometers":     booking.Kilometers,
			"fuel_type":      booking.FuelType,
			"image":          booking.Image,
			"status":         booking.Status,
		},
	})
}

// Cancell booking
func CancelBooking(c *gin.Context) {
	id := c.Param("id")
	bookid, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid booking ID"})
		return
	}

	var cancel models.Booking
	if err := database.DB.First(&cancel, bookid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking ID not found"})
		return
	}

	if err := database.DB.Delete(&cancel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to cancel booking"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Booking cancelled", "Booking_ID": bookid})
}
