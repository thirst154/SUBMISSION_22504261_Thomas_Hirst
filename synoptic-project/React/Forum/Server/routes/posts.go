package routes

import (
	"Forum/Server/controllers"
	"Forum/Server/middleware"

	"github.com/gin-gonic/gin"
)

func PostRoutes(r *gin.RouterGroup) {

	protected := r.Group("/").Use(middleware.AuthMiddleware())

	r.GET("/", controllers.GetAllPosts)
	r.GET("/:id", controllers.GetPostByID)
	protected.POST("/", controllers.CreatePost)
	protected.PUT("/:id", controllers.UpdatePost)
	protected.DELETE("/:id", controllers.DeletePost)
}
