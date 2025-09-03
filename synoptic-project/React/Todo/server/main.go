package main

import (
	"Todo/server/controllers"
	"Todo/server/middleware"
	"Todo/server/models"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to the database
	models.ConnectDatabase()

	// Initialize the router
	r := gin.Default()

	// Middleware for authentication

	protected := r.Group("/").Use(middleware.AuthMiddleware())

	protected.GET("/todos", controllers.GetAllTodos)
	protected.POST("/todos", controllers.CreateTodo)
	protected.PUT("/todos/:id", controllers.UpdateTodo)
	protected.DELETE("/todos/:id", controllers.DeleteTodo)
	protected.PUT("/todos/:id/toggle", controllers.ToggleTodo)

	// User routes
	r.GET("/users/:id", controllers.GetUserByID)
	r.POST("/register", controllers.CreateUser)
	r.POST("/login", controllers.LoginUser)
	protected.PUT("/users/:id", controllers.UpdateUser)
	protected.DELETE("/users/:id", controllers.DeleteUser)
	protected.POST("/users/logout", controllers.LogoutUser)
	protected.GET("/user/me", controllers.GetCurrentUser)

	// Start the server
	r.Run(":8080")
}
