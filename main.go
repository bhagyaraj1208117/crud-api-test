package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

func DBconnect() {
	dsn := "host=aws-1-ap-southeast-1.pooler.supabase.com user=postgres.fwivaspkgzhrhhyudbdp password=nxtwave02025 dbname=postgres port=5432 sslmode=require TimeZone=Asia/Shanghai statement_cache_mode=describe"

	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		PrepareStmt: false,
	})
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	// Auto migrate the schema
	db.AutoMigrate(&User{}) //table autom
}

type User struct {
	ID    uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name  string `gorm:"not null" json:"name"`
	Email string `gorm:"uniqueIndex;not null" json:"email"`
}

func main() {
	// Initialize database connection
	DBconnect()

	app := fiber.New()

	// GET all users
	app.Get("/", func(c *fiber.Ctx) error {
		var users []User

		result := db.Find(&users)
		if result.Error != nil {
			log.Printf("Unable to query database: %v\n", result.Error)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Cannot query database",
			})
		}

		return c.JSON(fiber.Map{
			"message": "Users retrieved successfully",
			"users":   users,
			"count":   len(users),
		})
	})

	// POST create user
	app.Post("/create", func(c *fiber.Ctx) error {
		var user User
		if err := c.BodyParser(&user); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Cannot parse JSON",
			})
		}

		result := db.Create(&user)
		if result.Error != nil {
			log.Printf("Unable to insert to database: %v\n", result.Error)
			return c.Status(400).JSON(fiber.Map{
				"error": "Cannot insert to database",
			})
		}

		return c.Status(201).JSON(fiber.Map{
			"message": "User created successfully",
			"user":    user,
		})
	})

	// DELETE user by email
	app.Delete("/delete/:email", func(c *fiber.Ctx) error {
		email := c.Params("email")

		result := db.Where("email = ?", email).Delete(&User{})
		if result.Error != nil {
			log.Printf("Unable to delete from database: %v\n", result.Error)
			return c.Status(400).JSON(fiber.Map{
				"error": "Cannot delete from database",
			})
		}

		if result.RowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{
				"error": "User not found",
			})
		}

		return c.Status(200).JSON(fiber.Map{
			"message": "User deleted successfully",
		})
	})

	// PUT update user by email
	app.Put("/update/:email", func(c *fiber.Ctx) error {
		email := c.Params("email")
		var updateUser User

		if err := c.BodyParser(&updateUser); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Cannot parse JSON",
			})
		}

		result := db.Model(&User{}).Where("email = ?", email).Update("name", updateUser.Name)
		if result.Error != nil {
			log.Printf("Unable to update database: %v\n", result.Error)
			return c.Status(400).JSON(fiber.Map{
				"error": "Cannot update database",
			})
		}

		if result.RowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{
				"error": "User not found",
			})
		}

		return c.Status(200).JSON(fiber.Map{
			"message": "User updated successfully",
		})
	})

	log.Println("Server starting on port 8000")
	app.Listen(":8000")
}
