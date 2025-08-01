package controllers

import (
	"car-service/database"
	"car-service/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Add new cars

func AddCar(c *gin.Context) {
	var car models.Cars
	if err := c.ShouldBindJSON(&car); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&car).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add car"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Car added successfully",
		"ID":          car.ID,
		"brand":       car.Brand,
		"Fuel_type":   car.Fuel_type,
		"description": car.Description,
		"Image":       car.Image,
	})
}

// Get All cars
func AdminGetAll(c *gin.Context) {
	var cars []models.Cars
	if err := database.DB.Find(&cars).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error": "Failed to Get cars"})
		return
	}
	c.JSON(http.StatusOK, cars)
}


//get car by id
func GetCarByID(c *gin.Context) {
	id := c.Param("id")
	var car models.Cars

	if err := database.DB.First(&car, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Car not found"})
		return
	}

	c.JSON(http.StatusOK, car)
}

//update car
func UpdateCar(c *gin.Context) {
	id := c.Param("id")

	var Car models.Cars

	if err := database.DB.Find(&Car, &id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"Error": "Data not found"})
		return
	}

	var updateCar models.Cars

	if err := c.ShouldBindJSON(&updateCar); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": err.Error()})
		return
	}
	//to verify it is not emty
	if updateCar.Brand != "" {
		Car.Brand = updateCar.Brand
	}
	if updateCar.Name != "" {
		Car.Name = updateCar.Name
	}
	if updateCar.Fuel_type != "" {
		Car.Fuel_type = updateCar.Fuel_type
	}
	if updateCar.Description != "" {
		Car.Description = updateCar.Description
	}
	if updateCar.Image != "" {
		Car.Image = updateCar.Image
	}

	//updates on databases
	if err := database.DB.Save(&Car).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error": "Failed to update car"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Updated sucessfully",
		"car":     Car,
	})
}


//delete car
func DeleteCar(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid car ID"})
		return
	}

	var car models.Cars
	if err := database.DB.First(&car, uint(id)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Car not found"})
		return
	}

	if err := database.DB.Unscoped().Delete(&car).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete car"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Car deleted successfully"})
}
