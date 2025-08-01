package routes

import (
	"car-service/constant"
	"car-service/controllers"
	"car-service/middleware"
	userhandlers "car-service/userHandlers"

	"github.com/gin-gonic/gin"
)

func Router(r *gin.Engine) {
	// Public routes
	r.POST("/signin", controllers.Registeration)
	r.POST("/login", controllers.Login)
	r.GET("/home", controllers.Home)

	// Protected routes
	userGroup := r.Group("/user")
	userGroup.Use(middleware.AuthMid(constant.User))
	{
		userGroup.POST("/booking/:id", userhandlers.BookingHandler)
		userGroup.DELETE("/booking/:id", userhandlers.CancelBooking)
		userGroup.GET("/history", userhandlers.HistoryHandler)
		userGroup.DELETE("/cancel",userhandlers.CancelBooking)
		userGroup.GET("/profile", userhandlers.Profile)
		userGroup.PATCH("/update", userhandlers.ProfileUpdate)
		userGroup.POST("/logout", controllers.LogoutUserOrAdmin)

	}

	// Admin routes
	adminGroup := r.Group("/admin")
	adminGroup.POST("/login", controllers.Login) // public
	adminGroup.Use(middleware.AuthMid(constant.Admin))
	{
		adminGroup.GET("/dashboard", controllers.FullBooking)
		adminGroup.GET("/today", controllers.GetTodaysBookings)
		adminGroup.GET("/profile", controllers.AdminProfile)
		adminGroup.PATCH("/profileupdate", controllers.AdminProfileupdates)
		adminGroup.POST("/car", controllers.AddCar)
		adminGroup.GET("/cars", controllers.AdminGetAll)
		adminGroup.GET("/car/:id", controllers.GetCarByID) 
		adminGroup.PUT("/car/:id", controllers.UpdateCar)
		adminGroup.DELETE("/car/:id", controllers.DeleteCar)
		adminGroup.PATCH("/user/:id", controllers.UpdateuserAdmin)
		adminGroup.GET("/allusers", controllers.GetAllUsers)
		adminGroup.POST("/adduser",controllers.AddnewUser)
		adminGroup.DELETE("/user/:id",controllers.DeleteUser)
		adminGroup.GET("/staffs",controllers.GetStaff)
		adminGroup.POST("/addstaff",controllers.AddnewStaff)
		adminGroup.PUT("/staff/:id", controllers.UpdateStaffByAdmin)

		adminGroup.PUT("/user/:id",userhandlers.ProfileUpdate)
		adminGroup.POST("/assign-staff/:id", controllers.AssignStaffToBooking)
		adminGroup.POST("/logout", controllers.LogoutUserOrAdmin)

	}

	//staff section
	staffGroup := r.Group("/staff")
	staffGroup.POST("/signin", controllers.StaffSignin)
	staffGroup.POST("/login", controllers.StaffLogin)
	staffGroup.Use(middleware.AuthMid(constant.Staff))
	{
		
		staffGroup.GET("/dashbord",controllers.AssignedService)
		staffGroup.PATCH("/update", controllers.ProfileUpdateStaff)
		staffGroup.PATCH("/serviceupdate",controllers.UpdateService)
		staffGroup.GET("/profile",controllers.StaffProfile)
		staffGroup.POST("/logout", controllers.LogoutUserOrAdmin)
	}
}
