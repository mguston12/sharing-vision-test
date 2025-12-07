package config

import (
	"log"
	"sharing-vision-test/internal/entity"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := "root:password@tcp(127.0.0.1:3306)/article?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}

	err = DB.AutoMigrate(&entity.Article{})
	if err != nil {
		log.Fatalf("Gagal melakukan migrasi: %v", err)
	}

	log.Println("Koneksi database berhasil dan migrasi selesai.")
}
