package main

import (
	"fmt"
	"log"

	"gorm/internal/config"
	"gorm/internal/db"
	"gorm/internal/models"
)

func main() {
	// Загрузка конфигурации
	cfg := config.FromEnv()

	// Подключение к БД
	database, err := db.Open(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// AutoMigrate (создание таблиц)
	if err := database.AutoMigrate(&models.User{}); err != nil {
		log.Fatal("Failed to migrate:", err)
	}

	fmt.Println("✅ Database connected and migrated successfully!")

	// Пример создания пользователя
	user := models.User{
		Name:  "John Doe",
		Email: "john@example.com",
		Age:   30,
	}

	if err := database.Create(&user).Error; err != nil {
		log.Println("Failed to create user:", err)
	} else {
		fmt.Printf("✅ Created user: %s (ID: %d)\n", user.Name, user.ID)
	}

	// Пример чтения пользователей
	var users []models.User
	database.Find(&users)
	fmt.Printf("📋 Total users: %d\n", len(users))

	// Держим контейнер запущенным
	select {}
}
