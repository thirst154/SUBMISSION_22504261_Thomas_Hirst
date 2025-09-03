package controllers

import (
	"Forum/Server/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PostResponse struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
}

func SanitizePost(post *models.Post) PostResponse {

	var user *models.User
	var err error
	if user, err = models.GetUserByID(post.UserID); err != nil {
		user = &models.User{}
	}

	return PostResponse{
		ID:       post.ID,
		Title:    post.Title,
		Content:  post.Content,
		UserID:   post.UserID,
		Username: user.Username,
	}
}

// GET posts/
// GetAllPosts retrieves all posts

func GetAllPosts(c *gin.Context) {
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

	c.JSON(http.StatusOK, sanitizedPosts)
}

// GET posts/:id
// GetPostByID retrieves a post by ID

func GetPostByID(c *gin.Context) {
	id := c.Param("id")

	// check if id is empty
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Post ID is required"})
		return
	}

	//Convert id to uint
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	// Get post
	post, err := models.GetPostByID(uint(idUint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}
	c.JSON(http.StatusOK, SanitizePost(post))
}

// POST posts/
// CreatePost creates a new post

func CreatePost(c *gin.Context) {

	type createPostRequest struct {
		Title   string `json:"title" binding:"required"`
		Content string `json:"content" binding:"required"`
	}

	// check new post input
	var post createPostRequest
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// check if user is logged in
	if c.GetUint("user_id") == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not logged in"})
		return
	}

	// check if user exists
	user, err := models.GetUserByID(c.GetUint("user_id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	newPost := models.Post{
		Title:   post.Title,
		Content: post.Content,
		UserID:  c.GetUint("user_id"),
		User:    *user,
	}

	// create new post in posts table
	if err := models.CreatePost(&newPost); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create post"})
		return
	}
	c.JSON(http.StatusCreated, SanitizePost(&newPost))
}

// PUT posts/:id
// UpdatePost updates an existing post

func UpdatePost(c *gin.Context) {
	id := c.Param("id")

	// check if id is empty
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Post ID is required"})
		return
	}

	//Convert id to uint
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	type updatePostRequest struct {
		Title   string `json:"title" binding:"required"`
		Content string `json:"content" binding:"required"`
	}

	// check new post input
	var post updatePostRequest
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// check if user is logged in
	if c.GetUint("user_id") == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not logged in"})
		return
	}

	// check if post exists
	existingPost, err := models.GetPostByID(uint(idUint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}
	// check if user is the owner of the post
	if existingPost.UserID != c.GetUint("user_id") {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not authorized to update this post"})
		return
	}

	// update post
	existingPost.Title = post.Title
	existingPost.Content = post.Content

	if err := models.UpdatePost(existingPost); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update post"})
		return
	}
	c.JSON(http.StatusOK, SanitizePost(existingPost))
}

// DELETE posts/:id
// DeletePost deletes a post by IDpost

func DeletePost(c *gin.Context) {
	id := c.Param("id")

	// check if id is empty
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Post ID is required"})
		return
	}

	//Convert id to uint
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	// check if user is logged in
	if c.GetUint("user_id") == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not logged in"})
		return
	}
	// check if post exists
	existingPost, err := models.GetPostByID(uint(idUint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}
	// check if user is the owner of the post
	if existingPost.UserID != c.GetUint("user_id") {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not authorized to delete this post"})
		return
	}

	if err := models.DeletePost(uint(idUint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete post"})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
