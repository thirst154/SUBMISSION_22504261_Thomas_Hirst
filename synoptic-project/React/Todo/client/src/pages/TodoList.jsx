import { useState, useEffect } from "react";
import { useAuth } from "../context/AuthContext";
import "./TodoList.css";

export default function TodoList() {
  const [todos, setTodos] = useState([]);
  const [newTodo, setNewTodo] = useState("");
  const { user } = useAuth();

  useEffect(() => {
    if (user) {
      fetch("http://localhost:8080/todos", {
        method: "GET",
        headers: {
          Authorization: `Bearer ${localStorage.getItem("token")}`,
        },
      })
        .then((response) => response.json())
        .then((data) => setTodos(data))
        .catch((error) => console.error("Error fetching todos:", error));
    }
  }, [user]);

  const handleSubmit = (e) => {
    e.preventDefault();
    if (!newTodo.trim()) return;

    const todoData = {
      title: newTodo.trim(),
      completed: false,
    };

    fetch("http://localhost:8080/todos", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${localStorage.getItem("token")}`,
      },
      body: JSON.stringify({
        title: todoData.title,
        completed: todoData.completed,
      }),
    })
      .then((response) => {
        if (!response.ok) {
          throw new Error("Failed to create todo");
        }
        return response.json();
      })
      .then((data) => {
        console.log("Server response:", data);
        if (data && data.id) {
          setTodos((prevTodos) => [...prevTodos, data]);
          setNewTodo("");
        } else {
          throw new Error("Invalid response from server");
        }
      })
      .catch((error) => {
        console.error("Error adding todo:", error);
        // Keep the input value if there's an error
        setNewTodo(todoData.title);
      });
  };

  const handleDelete = (id) => {
    fetch(`http://localhost:8080/todos/${id}`, {
      method: "DELETE",
      headers: {
        Authorization: `Bearer ${localStorage.getItem("token")}`,
      },
    })
      .then(() => {
        setTodos(todos.filter((todo) => todo.id !== id));
      })
      .catch((error) => console.error("Error deleting todo:", error));
  };

  const handleToggleComplete = (id) => {
    // Create a new array with updated todo
    const updatedTodos = todos.map((todo) => {
      if (todo.id === id) {
        return { ...todo, completed: !todo.completed };
      }
      return todo;
    });
    setTodos(updatedTodos);

    // Send the request to the server
    fetch(`http://localhost:8080/todos/${id}/toggle`, {
      method: "PUT",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${localStorage.getItem("token")}`,
      },
    })
      .then((response) => response.json())
      .then((updatedTodo) => {
        // Update with server response
        setTodos(todos.map((todo) => (todo.id === id ? updatedTodo : todo)));
      })
      .catch((error) => {
        console.error("Error updating todo:", error);
        // Revert the optimistic update if the request fails
        setTodos(
          todos.map((todo) =>
            todo.id === id ? { ...todo, completed: !todo.completed } : todo
          )
        );
      });
  };

  return (
    <div className="todo-list">
      <h1>My Todos</h1>
      <form onSubmit={handleSubmit} className="todo-form">
        <input
          type="text"
          value={newTodo}
          onChange={(e) => setNewTodo(e.target.value)}
          placeholder="Add a new todo..."
          className="todo-input"
        />
        <button type="submit" className="add-button">
          Add
        </button>
      </form>
      <ul className="todos">
        {todos.map((todo) => (
          <li
            key={todo.id}
            className={`todo-item ${todo.completed ? "completed" : ""}`}
          >
            <div className="todo-content">
              <input
                type="checkbox"
                checked={todo.completed}
                onChange={() => handleToggleComplete(todo.id)}
                className="todo-checkbox"
              />
              <span className="todo-text">{todo.title}</span>
            </div>
            <button
              onClick={() => handleDelete(todo.id)}
              className="delete-button"
            >
              X
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
