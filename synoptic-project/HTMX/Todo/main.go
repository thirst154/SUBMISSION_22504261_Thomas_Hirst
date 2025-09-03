package main

import (
	"Todo/controllers"
	"Todo/middleware"
	"Todo/models"
	"strings"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to the database
	models.ConnectDatabase()

	// Initialize the router
	r := gin.Default()

	// Middleware for authentication
	protected := r.Group("/").Use(middleware.AuthMiddleware())

	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.tmpl", gin.H{
			"title": "Home",
		})
	})

	// Login route
	r.GET("/login", func(c *gin.Context) {
		c.HTML(200, "login.tmpl", gin.H{
			"title": "Login",
		})
	})

	// Register route
	r.GET("/register", func(c *gin.Context) {
		c.HTML(200, "register.tmpl", gin.H{})
	})

	// Todos route
	r.GET("/todos", middleware.AuthMiddleware(), func(c *gin.Context) {
		// Get user's todos from the database
		userID := c.GetUint("userID")
		todos, err := models.GetUserTodos(userID)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to fetch todos"})
			return
		}

		// Get the token from the query parameter
		token := c.Query("token")
		if token == "" {
			// If no token in query, try to get it from the Authorization header
			authHeader := c.GetHeader("Authorization")
			if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
				token = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		c.HTML(200, "todos.tmpl", gin.H{
			"Todos": todos,
			"Token": token,
		})
	})

	// Todo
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
