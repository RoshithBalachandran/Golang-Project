package models

import (
	"gorm.io/gorm"
	"time"
)

// Booking struct
type Booking struct {
	gorm.Model

	User_ID uint  `json:"user_id"`
	User    Users `gorm:"foreignKey:User_ID"`

	CarID uint `json:"car_id"`
	Car   Cars `gorm:"foreignKey:CarID"`

	StaffID *uint `json:"staff_id"`
	Staff   Users `gorm:"foreignKey:StaffID"`

	VehicleNumber string    `json:"vehicle_number"`
	Kilometers    string    `json:"kilometers"`
	FuelType      string    `json:"fuel_type"`
	Image         string    `json:"image"`
	BookingTime   time.Time `json:"booking_time"`
	Status        string    `json:"status" gorm:"default:'Pending'"`

	StartingTime *time.Time `json:"starting_time"`
	EndingTime   *time.Time `json:"ending_time"`
	Date         time.Time  `json:"date"`
}

// Request body struct
type BookingRequest struct {
	VehicleNumber string    `json:"vehicle_number" binding:"required"`
	Kilometers    string    `json:"kilometers" binding:"required"`
	FuelType      string    `json:"fuel_type" binding:"required"`
	Image         string    `json:"image" binding:"required"`
	Booking_time  time.Time `json:"booking_time"`
	Date          time.Time  `json:"date"`
}

// Booking response struct

type BookingResponse struct {
	ID            uint       `json:"id"`
	UserID        uint       `json:"user_id"`
	UserName      string     `json:"user_name"`
	UserEmail     string     `json:"user_email"`
	CarID         uint       `json:"car_id"`
	CarBrand      string     `json:"car_brand"`
	CarModel      string     `json:"car_model"`
	VehicleNumber string     `json:"vehicle_number"`
	Kilometers    string     `json:"kilometers"`
	FuelType      string     `json:"fuel_type"`
	Status        string     `json:"status"`
	BookingTime   time.Time  `jsom:"booking_time"`
	StartingTime  *time.Time `json:"starting_time"`
	EndingTime    *time.Time `json:"ending_time"`
	Date          time.Time  `json:"date"`

}

// AdminBookingResponse is for full booking with user details
type AdminBookingResponse struct {
	ID            uint      `json:"id"`
	UserID        uint      `json:"user_id"`
	UserName      string    `json:"user_name"`
	UserEmail     string    `json:"user_email"`
	UserPhone     string    `json:"user_phone"`
	CarID         uint      `json:"car_id"`
	CarBrand      string    `json:"car_brand"`
	CarModel      string    `json:"car_model"`
	VehicleNumber string    `json:"vehicle_number"`
	Kilometers    string    `json:"kilometers"`
	FuelType      string    `json:"fuel_type"`
	Status        string    `json:"status"`
	StaffID       *uint     `json:"staff_id,omitempty"`
	StaffName     string    `json:"staff_name,omitempty"`
	BookingTime   string    `json:"booking_time"`
	StartingTime  time.Time `json:"start_time"`
	EndingTime    time.Time `json:"end_time"`
	Date          time.Time  `json:"date"`

}

// Update booking struct
type UpdateServiceRequest struct {
	BookingID     uint      `json:"booking_id" binding:"required"`
	Status        string    `json:"status"`
	Kilometers    string    `json:"kilometers"`
	VehicleNumber string    `json:"vehicle_number"`
	Starting_time time.Time `json:"starting_time"`
	Ending_time   time.Time `json:"ending_time"`
	Date           *time.Time `json:"date"` 
}
