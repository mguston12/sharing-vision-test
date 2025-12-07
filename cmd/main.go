// cmd/main.go (Updated)
package main

import (
    "log"
    "net/http"
    "sharing-vision-test/internal/routes"
    
    "sharing-vision-test/internal/config" 

    "github.com/gorilla/handlers"
)


func main() {
    config.InitDB() 
    
    r := routes.NewRouter(config.DB) 
    
    allowedOrigins := handlers.AllowedOrigins([]string{"http://localhost:3000"})
    allowedMethods := handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
    allowedHeaders := handlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization"})

    corsHandler := handlers.CORS(allowedOrigins, allowedMethods, allowedHeaders)(r)
    
    log.Println("Server running on :8080")
    if err := http.ListenAndServe(":8080", corsHandler); err != nil {
        log.Fatal(err)
    }
}