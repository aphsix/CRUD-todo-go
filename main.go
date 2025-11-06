package main
import (
	// "fmt"
	"log" // standard library: logging utilities (Println, Fatalf, etc.)
	"os"  // standard library: OS interaction (environment variables, args, file paths)
	"github.com/joho/godotenv"
	//standard libraries


	"CRUD-todo-go/config"

	// _"CRUD-todo-go/docs"

)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize database connection (GORM + MySQL)
	config.ConnectDatabase()

	// NOTE: The original project referenced a `docs` package with BuildApi.
	// That package is not present in this workspace. For now we start a
	// placeholder for the application lifecycle after DB init.
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8083"
	}
	log.Printf("Database initialized. (placeholder) Server would start on port %s", port)
}
