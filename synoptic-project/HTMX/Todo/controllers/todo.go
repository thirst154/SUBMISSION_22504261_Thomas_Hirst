package controllers

import (
	"Todo/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

type todoEdit struct {
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// GET /todos"
func GetAllTodos(c *gin.Context) {
	// get user
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}
	// get todos for user
	todos, err := models.GetUserTodos(userID.(uint))
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch todos"})
		return
	}
	c.JSON(200, todos)
}

// POST /todos"
func CreateTodo(c *gin.Context) {
	// get user
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	title := c.PostForm("title")
	if title == "" {
		c.JSON(400, gin.H{"error": "Title is required"})
		return
	}

	newTodo := models.Todo{
		Title:     title,
		Completed: false,
		UserID:    userID.(uint),
	}

	if err := models.CreateTodo(&newTodo); err != nil {
		c.JSON(500, gin.H{"error": "Failed to create todo"})
		return
	}

	// Return HTML for the new todo item
	c.HTML(200, "components/todo-item.tmpl", gin.H{
		"Todo": newTodo,
	})
}

// PATCH /todos/:id"
func UpdateTodo(c *gin.Context) {
	// get user
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	var todo todoEdit
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	id := c.Param("id")
	todoID, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid todo ID"})
		return
	}

	existingTodo, err := models.GetTodoByID(uint(todoID))
	if err != nil || existingTodo.UserID != userID.(uint) {
		c.JSON(404, gin.H{"error": "Todo not found"})
		return
	}

	existingTodo.Title = todo.Title
	existingTodo.Completed = todo.Completed

	if err := models.UpdateTodo(existingTodo); err != nil {
		c.JSON(500, gin.H{"error": "Failed to update todo"})
		return
	}

	c.JSON(200, existingTodo)
}

// DELETE /todos/:id"
func DeleteTodo(c *gin.Context) {
	// get user
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	id := c.Param("id")
	// Check Param
	if id == "" {
		c.JSON(400, gin.H{"error": "Todo ID is required"})
		return
	}

	// Cheks if ID is a number
	todoID, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid todo ID"})
		return
	}

	// Check if todo exists
	existingTodo, err := models.GetTodoByID(uint(todoID))
	if err != nil || existingTodo.UserID != userID.(uint) {
		c.JSON(404, gin.H{"error": "Todo not found"})
		return
	}

	// Delete todo
	if err := models.DeleteTodo(uint(todoID)); err != nil {
		c.JSON(500, gin.H{"error": "Failed to delete todo"})
		return
	}

	// Return empty response since HTMX will remove the element from the DOM
	c.Status(204)
}

// PUT /todos/:id/toggle"
func ToggleTodo(c *gin.Context) {
	// get user
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	// Check if ID is a number
	id := c.Param("id")
	todoID, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid todo ID"})
		return
	}

	// Check if todo exists
	existingTodo, err := models.GetTodoByID(uint(todoID))
	if err != nil || existingTodo.UserID != userID.(uint) {
		c.JSON(404, gin.H{"error": "Todo not found"})
		return
	}

	// Toggle todo completion
	if err := models.ToggleTodoCompletion(uint(todoID)); err != nil {
		c.JSON(500, gin.H{"error": "Failed to toggle todo completion"})
		return
	}

	// Get the updated todo
	existingTodo, err = models.GetTodoByID(uint(todoID))
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch updated todo"})
		return
	}

	// Return HTML for the updated todo item
	c.HTML(200, "components/todo-item.tmpl", gin.H{
		"Todo": existingTodo,
	})
}
