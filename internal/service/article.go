package service

import (
	"errors"
	"sharing-vision-test/internal/data"
	"sharing-vision-test/internal/entity"
	"strings"
)

type ArticleService interface {
	Create(req entity.ArticleRequest) (entity.Article, error)
	FindAll(limit, offset int) ([]entity.Article, error)
	FindByID(id uint) (entity.Article, error)
	Update(id uint, req entity.ArticleRequest) error
	Delete(id uint) error
}

type articleService struct {
	repo data.ArticleData
}

func NewArticleService(repo data.ArticleData) ArticleService {
	return &articleService{repo: repo}
}

func (s *articleService) validate(req entity.ArticleRequest) error {
	if len(req.Title) < 20 {
		return errors.New("Title harus minimal 20 karakter")
	}
	if len(req.Content) < 200 {
		return errors.New("Content harus minimal 200 karakter")
	}
	if len(req.Category) < 3 {
		return errors.New("Category harus minimal 3 karakter")
	}

	status := strings.ToLower(req.Status)

	if status != "published" && status != "draft" && status != "trashed" {
		return errors.New("Status harus 'published', 'draft', atau 'trashed'")
	}
	return nil
}

func (s *articleService) Create(req entity.ArticleRequest) (entity.Article, error) {
	if err := s.validate(req); err != nil {
		return entity.Article{}, err
	}
	article := entity.Article{
		Title:    req.Title,
		Content:  req.Content,
		Category: req.Category,
		Status:   req.Status,
	}
	return s.repo.CreateArticle(article)
}

func (s *articleService) FindAll(limit, offset int) ([]entity.Article, error) {
	return s.repo.FindAll(limit, offset)
}

func (s *articleService) FindByID(id uint) (entity.Article, error) {
	article, err := s.repo.FindByID(id)
	if err != nil {
		return entity.Article{}, errors.New("Article tidak ditemukan")
	}
	return article, nil
}

func (s *articleService) Update(id uint, req entity.ArticleRequest) error {
	if err := s.validate(req); err != nil {
		return err
	}

	existingArticle, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("Article tidak ditemukan")
	}

	existingArticle.Title = req.Title
	existingArticle.Content = req.Content
	existingArticle.Category = req.Category
	existingArticle.Status = req.Status

	return s.repo.UpdateArticle(existingArticle)
}

func (s *articleService) Delete(id uint) error {
	existingArticle, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("Article tidak ditemukan")
	}

	updateReq := entity.ArticleRequest{
		Title:    existingArticle.Title,
		Content:  existingArticle.Content,
		Category: existingArticle.Category,
		Status:   "trashed",
	}
	return s.Update(id, updateReq)
}
