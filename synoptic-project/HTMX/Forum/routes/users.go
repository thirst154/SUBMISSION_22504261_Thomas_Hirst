package routes

import (
	"Forum/Server/controllers"
	"Forum/Server/middleware"

	"github.com/gin-gonic/gin"
)

func UserRoutes(r *gin.RouterGroup) {

	protected := r.Group("/").Use(middleware.AuthMiddleware())

	r.GET("/", controllers.GetAllUsers)
	r.GET("/:id", controllers.GetUserProfilePage)
	r.POST("/register", controllers.CreateUser)
	protected.PATCH("/:id", controllers.UpdateUser)
	protected.DELETE("/:id", controllers.DeleteUser)
	r.GET("/:id/posts", controllers.GetUserPosts)

	r.POST("/login", controllers.LoginUser)
	protected.POST("/logout", controllers.LogoutUser)

	protected.GET("/me", controllers.GetCurrentUser)
	protected.GET("/profile", controllers.ProfilePage)

}
