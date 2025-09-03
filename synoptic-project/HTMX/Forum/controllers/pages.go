package controllers

import (
	"Forum/Server/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func getToken(c *gin.Context) string {
	// First check Authorization header
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}

	// Then check query parameters
	token := c.Query("token")
	if token != "" {
		return token
	}

	return ""
}

func IndexPage(c *gin.Context) {
	token := getToken(c)

	posts, err := models.GetAllPosts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch posts"})
		return
	}

	// create a sanitized version of posts
	sanitizedPosts := make([]PostResponse, len(posts))
	for i := range posts {
		sanitizedPosts[i] = SanitizePost(&posts[i])
	}

	c.HTML(http.StatusOK, "index.tmpl", gin.H{
		"title": "Home",
		"Posts": sanitizedPosts,
		"token": token,
	})
}

func LoginPage(c *gin.Context) {
	token := getToken(c)

	c.HTML(http.StatusOK, "Login.tmpl", gin.H{
		"title": "Login",
		"token": token,
	})
}

func RegisterPage(c *gin.Context) {
	token := getToken(c)

	c.HTML(http.StatusOK, "register.tmpl", gin.H{
		"title": "Create a new account",
		"token": token,
	})
}

func CreatePostPage(c *gin.Context) {
	token := getToken(c)
	if token == "" {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	c.HTML(http.StatusOK, "createpost.tmpl", gin.H{
		"title": "Create a new post",
		"token": token,
	})
}

func ProfilePage(c *gin.Context) {
	token := getToken(c)
	if token == "" {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	// Get user ID from token
	userID := c.GetUint("user_id")
	if userID == 0 {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	// Get user info
	user, err := models.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user info"})
		return
	}

	// Get user's posts
	posts, err := models.GetPostsByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user posts"})
		return
	}

	// create a sanitized version of posts
	sanitizedPosts := make([]PostResponse, len(posts))
	for i := range posts {
		sanitizedPosts[i] = SanitizePost(&posts[i])
	}

	c.HTML(http.StatusOK, "profile.tmpl", gin.H{
		"title": "Profile",
		"token": token,
		"user":  user,
		"Posts": sanitizedPosts,
	})
}

func GetPostPage(c *gin.Context) {
	token := getToken(c)

	postID := c.Param("id")
	postIDUint, err := strconv.ParseUint(postID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	post, err := models.GetPostByID(uint(postIDUint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch post"})
		return
	}

	// create a sanitized version of the post
	sanitizedPost := SanitizePost(post)

	c.HTML(http.StatusOK, "post.tmpl", gin.H{
		"Post":  sanitizedPost,
		"token": token,
	})
}

func GetUserProfilePage(c *gin.Context) {
	userID := c.Param("id")
	userIDUint, err := strconv.ParseUint(userID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := models.GetUserByID(uint(userIDUint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user"})
		return
	}

	posts, err := models.GetPostsByUserID(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user posts"})
		return
	}
	// create a sanitized version of posts
	sanitizedPosts := make([]PostResponse, len(posts))
	for i := range posts {
		sanitizedPosts[i] = SanitizePost(&posts[i])
	}

	c.HTML(http.StatusOK, "userprofile.tmpl", gin.H{
		"User":  user,
		"Posts": sanitizedPosts,
		"title": user.Username + "'s Profile",
	})
}
