package entity

import "time"

type Article struct {
	ID          uint      `gorm:"primaryKey;column:id" json:"id"`
	Title       string    `gorm:"type:varchar(200);not null" json:"title"`
	Content     string    `gorm:"type:text;not null" json:"content"`
	Category    string    `gorm:"type:varchar(100);not null" json:"category"`
	CreatedDate time.Time `gorm:"autoCreateTime;column:created_date" json:"created_date"`
	UpdatedDate time.Time `gorm:"autoUpdateTime;column:updated_date" json:"updated_date"`
	Status      string    `gorm:"type:varchar(100);not null" json:"status"`
}

func (Article) TableName() string {
	return "posts"
}

type ArticleRequest struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	Category string `json:"category"`
	Status   string `json:"status"`
}
