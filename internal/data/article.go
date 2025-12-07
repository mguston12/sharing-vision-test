package data

import (
	"sharing-vision-test/internal/entity"

	"gorm.io/gorm"
)

type ArticleData interface {
	CreateArticle(article entity.Article) (entity.Article, error)
	FindAll(limit, offset int) ([]entity.Article, error)
	FindByID(id uint) (entity.Article, error)
	UpdateArticle(article entity.Article) error
	DeleteArticle(id uint) error
}

type articleData struct {
	db *gorm.DB
}

func NewArticleData(db *gorm.DB) ArticleData {
	return &articleData{db: db}
}

func (r *articleData) CreateArticle(article entity.Article) (entity.Article, error) {
	result := r.db.Create(&article)
	return article, result.Error
}

func (r *articleData) FindAll(limit, offset int) ([]entity.Article, error) {
	var articles []entity.Article
	result := r.db.Limit(limit).Offset(offset).Find(&articles)
	return articles, result.Error
}

func (r *articleData) FindByID(id uint) (entity.Article, error) {
	var article entity.Article
	result := r.db.First(&article, id)
	return article, result.Error
}

func (r *articleData) UpdateArticle(article entity.Article) error {
	result := r.db.Save(&article)
	return result.Error
}

func (r *articleData) DeleteArticle(id uint) error {
	result := r.db.Delete(&entity.Article{}, id)
	return result.Error
}
