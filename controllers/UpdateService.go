package controllers

import (
	"car-service/database"
	"car-service/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

//update service by staff when work is completed
func UpdateService(c *gin.Context) {
	var update models.UpdateServiceRequest

	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	var booking models.Booking
	if err := database.DB.First(&booking, update.BookingID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	updates := map[string]interface{}{}

	if update.Status != "" {
		updates["status"] = update.Status
		if update.Status == "Completed" {
			now := time.Now()
			updates["ending_time"] = now
		}
	}

	if update.Kilometers != "" {
		updates["kilometers"] = update.Kilometers
	}

	if update.VehicleNumber != "" {
		updates["vehicle_number"] = update.VehicleNumber
	}

	if update.Date != nil && !update.Date.IsZero() {
		updates["date"] = update.Date
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No valid fields to update"})
		return
	}

	if err := database.DB.Model(&booking).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update booking"})
		return
	}

	var updatedBooking models.Booking
	if err := database.DB.
		Preload("User").
		Preload("Car").
		Preload("Staff").
		First(&updatedBooking, booking.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch updated booking with relations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking updated successfully",
		"booking": updatedBooking,
	})
}
