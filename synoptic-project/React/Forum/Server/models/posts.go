package models

type Post struct {
	ID      uint   `json:"id" gorm:"primaryKey"`
	Title   string `json:"title"`
	Content string `json:"content"`
	UserID  uint   `json:"user_id"`
	User    User   `json:"user" gorm:"foreignKey:UserID"`
}

func GetPostByID(id uint) (*Post, error) {
	var post Post
	if err := DB.First(&post, id).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func CreatePost(post *Post) error {
	if err := DB.Create(post).Error; err != nil {
		return err
	}
	return nil
}
func UpdatePost(post *Post) error {
	if err := DB.Save(post).Error; err != nil {
		return err
	}
	return nil
}
func DeletePost(id uint) error {
	var post Post
	if err := DB.First(&post, id).Error; err != nil {
		return err
	}
	if err := DB.Delete(&post).Error; err != nil {
		return err
	}
	return nil
}
func GetAllPosts() ([]Post, error) {
	var posts []Post
	if err := DB.Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}
func GetPostsByUserID(userID uint) ([]Post, error) {
	var posts []Post
	if err := DB.Where("user_id = ?", userID).Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}
