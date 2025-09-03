package main

import (
	"Forum/Server/controllers"
	"Forum/Server/models"
	"Forum/Server/routes"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to the database
	models.ConnectDatabase()

	r := gin.Default()

	// Load templates
	r.LoadHTMLGlob("templates/**/*.tmpl")

	// Serve static files
	r.Static("/static", "./static")

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/", controllers.IndexPage)
	r.GET("/login", controllers.LoginPage)
	r.GET("/register", controllers.RegisterPage)
	r.GET("/create", controllers.CreatePostPage)

	users := r.Group("/users")
	routes.UserRoutes(users)

	posts := r.Group("/posts")
	routes.PostRoutes(posts)

	r.Run(":8080")
}
