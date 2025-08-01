package userhandlers

import (
	"car-service/database"
	"car-service/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// User booking history handler
func HistoryHandler(c *gin.Context) {
	user, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user not found in context"})
		return
	}

	userID, ok := user.(uint)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID type"})
		return
	}

	var bookings []models.Booking
	err := database.DB.
		Preload("Car").
		Preload("Staff").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&bookings).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch booking history"})
		return
	}

	if len(bookings) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "no booking history found"})
		return
	}

	history := make([]gin.H, 0, len(bookings))
	for _, b := range bookings {
		entry := gin.H{
			"booking_id":     b.ID,
			"booking_date":   b.CreatedAt.Format("2006-01-02 15:04"),
			"status":         b.Status,
			"vehicle_number": b.VehicleNumber,
			"kilometers":     b.Kilometers,
			"fuel_type":      b.FuelType,
			"car": gin.H{
				"brand":     b.Car.Brand,
				"name":      b.Car.Name,
				"fuel_type": b.Car.Fuel_type,
				"image":     b.Car.Image,
			},
			"assigned_staff": nil,
		}

		// Only add staff details if assigned
		if b.StaffID != nil && b.Staff.ID != 0 {
			entry["assigned_staff"] = gin.H{
				"id":            b.Staff.ID,
				"Starting_time": b.StartingTime,
				"Ending_Time":   b.EndingTime,
				"first_name":    b.Staff.FirstName,
				"last_name":     b.Staff.LastName,
				"email":         b.Staff.Email,
				"phone":         b.Staff.PhoneNumber,
			}
		}

		history = append(history, entry)
	}

	c.JSON(http.StatusOK, history)
}
