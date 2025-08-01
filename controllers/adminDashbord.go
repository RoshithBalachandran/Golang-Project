package controllers

import (
	"car-service/database"
	"car-service/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)


func GetTodaysBookings(c *gin.Context) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	var bookings []models.Booking
	err := database.DB.
		Preload("User").
		Preload("Car").
		Preload("Staff").
		Where("date >= ? AND date < ?", startOfDay, endOfDay).
		Find(&bookings).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to fetch today's bookings",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "All bookings scheduled for today",
		"bookings": bookings,
	})
}


// FullBooking handles all bookings
func FullBooking(c *gin.Context) {
	var bookings []models.Booking
	var responses []models.AdminBookingResponse

	if err := database.DB.
		Preload("User").
		Preload("Car").
		Preload("Staff").
		Order("created_at DESC").
		Find(&bookings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch bookings"})
		return
	}

	for _, booking := range bookings {
		res := models.AdminBookingResponse{
			ID:            booking.ID,
			UserID:        booking.User_ID,
			UserName:      booking.User.FirstName,
			UserEmail:     booking.User.Email,
			UserPhone:     booking.User.PhoneNumber,
			CarID:         booking.CarID,
			CarBrand:      booking.Car.Brand,
			CarModel:      booking.Car.Name,
			VehicleNumber: booking.VehicleNumber,
			Kilometers:    booking.Kilometers,
			FuelType:      booking.FuelType,
			Status:        booking.Status,
			BookingTime:   booking.BookingTime.Format("2006-01-02 15:04"),
		}

		if booking.StaffID != nil {
			res.StaffID = booking.StaffID
			res.StaffName = booking.Staff.FirstName
		}

		responses = append(responses, res)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "All bookings fetched successfully",
		"count":    len(responses),
		"bookings": responses,
	})
}
