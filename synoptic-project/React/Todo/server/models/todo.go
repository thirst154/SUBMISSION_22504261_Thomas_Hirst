package models

type Todo struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
	UserID    uint   `json:"user_id"`
	User      User   `json:"user" gorm:"foreignKey:UserID"`
}

func GetTodoByID(id uint) (*Todo, error) {
	var todo Todo
	if err := DB.First(&todo, id).Error; err != nil {
		return nil, err
	}
	return &todo, nil
}

func CreateTodo(todo *Todo) error {
	if err := DB.Create(todo).Error; err != nil {
		return err
	}
	return nil
}

func UpdateTodo(todo *Todo) error {
	if err := DB.Save(todo).Error; err != nil {
		return err
	}
	return nil
}

func DeleteTodo(id uint) error {
	var todo Todo
	if err := DB.First(&todo, id).Error; err != nil {
		return err
	}
	if err := DB.Delete(&todo).Error; err != nil {
		return err
	}
	return nil
}

func GetAllTodos() ([]Todo, error) {
	var todos []Todo
	if err := DB.Find(&todos).Error; err != nil {
		return nil, err
	}
	return todos, nil
}

func ToggleTodoCompletion(id uint) error {
	var todo Todo
	if err := DB.First(&todo, id).Error; err != nil {
		return err
	}

	todo.Completed = !todo.Completed
	if err := DB.Save(&todo).Error; err != nil {
		return err
	}
	return nil
}
