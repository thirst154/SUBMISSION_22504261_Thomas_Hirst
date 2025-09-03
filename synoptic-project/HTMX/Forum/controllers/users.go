package controllers

import (
	"Forum/Server/libs"
	"Forum/Server/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type sanitizedUser struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

func sanitizeUser(user *models.User) sanitizedUser {
	return sanitizedUser{
		ID:       user.ID,
		Username: user.Username,
	}

}

// GET /users
// GetAllUsers retrieves all users

func GetAllUsers(c *gin.Context) {
	users, err := models.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}

	// create a sanitized version of users
	sanitizedUsers := make([]sanitizedUser, len(users))
	for i := range users {
		sanitizedUsers[i] = sanitizeUser(&users[i])
	}

	c.JSON(http.StatusOK, sanitizedUsers)
}

// GET /users/:id
// GetUserByID retrieves a user by ID

func GetUserByID(c *gin.Context) {
	id := c.Param("id")

	// check if id is empty
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	//Convert id to uint
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := models.GetUserByID(uint(idUint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusOK, sanitizeUser(user))
}

// POST /register
// CreateUser creates a new user

type createUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func CreateUser(c *gin.Context) {
	var user createUserRequest
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	existingUser, err := models.GetUserByUsername(user.Username)
	if err == nil && existingUser != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
		return
	}

	existingUser, err = models.GetUserByEmail(user.Email)
	if err == nil && existingUser != nil {
		// User with the same email already exists
		c.JSON(http.StatusConflict, gin.H{"error": "Email already in use"})
		return
	}

	salt := libs.GenerateRandomSalt(libs.SaltSize)

	newUser := models.User{
		Email:    user.Email,
		Username: user.Username,
		Password: libs.HashPassword(user.Password, salt),
		Salt:     string(salt),
	}

	if err := models.CreateUser(&newUser); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}
	c.JSON(http.StatusCreated, sanitizeUser(&newUser))
}

// POST /users/login
// LoginUser logs in a user and returns a JWT token
// This function handles user login and returns a JWT token

func LoginUser(c *gin.Context) {
	var loginRequest struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	user, err := models.GetUserByEmail(loginRequest.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Verify password
	if !libs.CheckPassword(user.Password, loginRequest.Password, []byte(user.Salt)) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Generate JWT token
	token, err := libs.GenerateJWT(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})

}

// POST /users/logout
// LogoutUser logs out a user

func LogoutUser(c *gin.Context) {
	// Invalidate the JWT token (if using a blacklist or similar approach)
	// For stateless JWT, just remove it from the client side
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

// PATCH /users/:id
// UpdateUser updates an existing user

func UpdateUser(c *gin.Context) {
	id := c.GetUint("user_id")

	type updateUserRequest struct {
		Email    string `json:"email" binding:"required,email"`
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	var user updateUserRequest

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	existingUser, err := models.GetUserByUsername(user.Username)
	if err == nil && existingUser != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
		return
	}

	existingUser, err = models.GetUserByEmail(user.Email)
	if err == nil && existingUser != nil {
		// User with the same email already exists
		c.JSON(http.StatusConflict, gin.H{"error": "Email already in use"})
		return
	}

	existingUser, err = models.GetUserByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found ID invalid"})
		return
	}

	updateUser := models.User{
		Email:    user.Email,
		Username: user.Username,
		Password: libs.HashPassword(user.Password, []byte(existingUser.Salt)),
	}

	if err := models.UpdateUser(&updateUser); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}
	c.JSON(http.StatusOK, sanitizeUser(&updateUser))
}

// DELETE /users/:id
// DeleteUser deletes a user by ID

func DeleteUser(c *gin.Context) {
	userID := c.GetUint("user_id")

	if err := models.DeleteUser(uint(userID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

// GET /users/:id/posts
// GetUserPosts retrieves all posts by a user

func GetUserPosts(c *gin.Context) {
	id := c.Param("id")
	// check if id is empty
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}
	//Convert id to uint
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	userID := uint(idUint)
	// check if user exists
	_, err = models.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	posts, err := models.GetPostsByUserID(userID)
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

// GET /users/me
// GetCurrentUser retrieves the current logged-in user
func GetCurrentUser(c *gin.Context) {
	userID := c.GetUint("user_id")
	user, err := models.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusOK, sanitizeUser(user))
}
