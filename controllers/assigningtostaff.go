package controllers

import (
	"car-service/constant"
	"car-service/database"
	"car-service/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// AssignStaffToBooking assign	s a staff to a booking
func AssignStaffToBooking(c *gin.Context) {
	var input struct {
		StaffID uint `json:"staff_id"`
	}
	bookingID := c.Param("id")
	id, err := strconv.Atoi(bookingID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid booking ID"})
		return
	}

	// Bind JSON input
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// Fetch booking by ID
	var booking models.Booking
	if err := database.DB.First(&booking, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	// Block assigning if booking is already completed or processing
	if booking.Status == "Completed" || booking.Status == "Processing" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot assign staff to a booking that is already in progress or completed"})
		return
	}

	// Fetch staff by ID
	var staff models.Users
	if err := database.DB.First(&staff, input.StaffID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Staff not found"})
		return
	}

	// Ensure selected user is a staff
	if staff.Role != constant.Staff {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Selected user is not a staff member"})
		return
	}

	// Assign staff and update status/time
	now := time.Now()
	booking.StaffID = &input.StaffID
	booking.Status = "Processing"
	booking.StartingTime = &now

	if err := database.DB.Save(&booking).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to assign staff"})
		return
	}

	// Load full updated booking
	var updatedBooking models.Booking
	if err := database.DB.
		Preload("User").
		Preload("Car").
		Preload("Staff").
		First(&updatedBooking, booking.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load updated booking"})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{
		"message":        "Staff assigned successfully",
		"booking_id":     updatedBooking.ID,
		"status":         updatedBooking.Status,
		"staff_id":       updatedBooking.Staff.ID,
		"staff_name":     updatedBooking.Staff.FirstName,
		"staff_email":    updatedBooking.Staff.Email,
		"staff_phone":    updatedBooking.Staff.PhoneNumber,
		"user_id":        updatedBooking.User.ID,
		"user_name":      updatedBooking.User.FirstName,
		"user_email":     updatedBooking.User.Email,
		"user_phone":     updatedBooking.User.PhoneNumber,
		"user_address":   updatedBooking.User.Address,
		"car_id":         updatedBooking.Car.ID,
		"car_name":       updatedBooking.Car.Name,
		"fuel_type":      updatedBooking.FuelType,
		"kilometers":     updatedBooking.Kilometers,
		"vehicle_number": updatedBooking.VehicleNumber,
		"image":          updatedBooking.Image,
		"starting_time":  updatedBooking.StartingTime,
		"ending_time":    updatedBooking.EndingTime,
	})
}
