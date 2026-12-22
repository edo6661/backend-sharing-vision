package models

import "time"

type Post struct {
	ID          int       `gorm:"column:Id;primaryKey;autoIncrement"`
	Title       string    `gorm:"column:Title;type:varchar(200);not null"`
	Content     string    `gorm:"column:Content;type:text;not null"`
	Category    string    `gorm:"column:Category;type:varchar(100);not null"`
	CreatedDate time.Time `gorm:"column:Created_date;autoCreateTime"`
	UpdatedDate time.Time `gorm:"column:Updated_date;autoUpdateTime"`
	Status      string    `gorm:"column:Status;type:varchar(100);not null"`
}

func (Post) TableName() string {
	return "posts"
}

type ArticleRequest struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	Category string `json:"category"`
	Status   string `json:"status"`
}

type ArticleResponse struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	Category string `json:"category"`
	Status   string `json:"status"`
}

func ToArticleResponse(post Post) ArticleResponse {
	return ArticleResponse{
		ID:       post.ID,
		Title:    post.Title,
		Content:  post.Content,
		Category: post.Category,
		Status:   post.Status,
	}
}
