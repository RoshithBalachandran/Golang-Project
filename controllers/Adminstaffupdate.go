package controllers

import (
	"car-service/database"
	"car-service/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

//update staff profile

func UpdateStaffByAdmin(c *gin.Context) {
    idParam := c.Param("id")
    id, err := strconv.Atoi(idParam)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid staff ID"})
        return
    }

    var update models.UpdateProfile
    if err := c.ShouldBindJSON(&update); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
        return
    }

    var staff models.Users
    if err := database.DB.First(&staff, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Staff not found"})
        return
    }

    if update.FirstName != "" {
        staff.FirstName = update.FirstName
    }
    if update.LastName != "" {
        staff.LastName = update.LastName
    }
    if update.Email != "" {
        staff.Email = update.Email
    }
    if update.PhoneNumber != "" {
        staff.PhoneNumber = update.PhoneNumber
    }
    if update.Address != "" {
        staff.Address = update.Address
    }

    if err := database.DB.Save(&staff).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update staff"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Staff updated successfully",
        "staff":   staff,
    })
}