package routes

import (
	"sharing-vision-test/internal/data"
	"sharing-vision-test/internal/handler"
	"sharing-vision-test/internal/service"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB) *mux.Router {
	r := mux.NewRouter()

    articleData := data.NewArticleData(db)
    articleService := service.NewArticleService(articleData)
    articleHandler := handler.NewArticleHandler(articleService)

    r.HandleFunc("/article", articleHandler.CreateArticle).Methods("POST") 
    
    r.HandleFunc("/article", articleHandler.GetArticles).Methods("GET") 
    
    r.HandleFunc("/article/{id}", articleHandler.UpdateArticle).Methods("PUT")
    r.HandleFunc("/article/{id}", articleHandler.DeleteArticle).Methods("DELETE")
    r.HandleFunc("/article/{id}", articleHandler.GetArticleByID).Methods("GET")

	return r
}