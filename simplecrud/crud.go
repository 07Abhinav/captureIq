package main

import (
	"fmt"
	// "context"
	"log"
	"os"
    "database/sql"
    _ "github.com/lib/pq"
    "github.com/joho/godotenv"
    "strconv"

	// "github.com/jackc/pgx/v5"
	"github.com/gofiber/fiber/v2"
	// "github.com/nedpals/supabase-go"
)
type People struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
}

var db *sql.DB
func main() {

    err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	databaseUri := os.Getenv("DATABASE_URL")

    if databaseUri == "" {
        log.Fatal("DATABASE_URL environment variable not set")
    }

    db, err = sql.Open("postgres", databaseUri)
    if err != nil {
        log.Fatalf("Failed to connect to the database: %v", err)
    }

    defer db.Close()

    err = db.Ping()
    if err != nil {
        log.Fatalf("Failed to ping the database: %v", err)
    }
    fmt.Println("Successfully connected to the database")

    app := fiber.New()

    api := app.Group("/api")

    setRoutes(api)

    log.Fatal(app.Listen(":3000"))

    // userId := createUser(db, "John Doe", "john.doe@example.com")
    // fmt.Println("New user ID:", userId)
}

func setRoutes(api fiber.Router) {
    api.Post("/person", createUser)
    api.Get("/person", getUsers)
    api.Get("/person/:id", getUserById)
    api.Put("/person/:id", updateUser)
    api.Delete("/person/:id", deleteUser)
}

func createUser(c *fiber.Ctx) error {
	user := new(People)

    if err := c.BodyParser(user); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Cannot parse JSON",
        })
    }
	err := db.QueryRow("INSERT INTO person (name, email) VALUES ($1, $2) RETURNING id", user.Name, user.Email).Scan(&user.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Cannot insert user",
        })
	}
	return c.Status(fiber.StatusCreated).JSON(user)
}

func getUsers(c *fiber.Ctx) error {
    rows, err := db.Query("SELECT id, name, email FROM person Order By id ASC")
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Cannot fetch users",
        })
    }
    defer rows.Close()

	users := []People{}

    for rows.Next() {
        var u People
        if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
                "error": "Cannot scan user",
            })
        }
        users = append(users, u)
    }
	return c.JSON(users)
}

func getUserById(c *fiber.Ctx) error {
    id, err := strconv.Atoi(c.Params("id"))
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid user ID",
        })
    }

    var user People
    err = db.QueryRow("Select id, name, email from person where id=$1", id).Scan(&user.ID, &user.Name, &user.Email)
    if err != nil {
        if err == sql.ErrNoRows {
            return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
                "error": "User not found",
            })
        }
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Cannot fetch user",
        })
    }
    return c.JSON(user)
}

func updateUser(c *fiber.Ctx) error {
    id, err := strconv.Atoi(c.Params("id"))
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid user ID",
        })
    }
    user := new(People)

    if err := c.BodyParser(user); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Cannot parse JSON",
        })
    }

    _, err = db.Exec("UPDATE person SET name=$1, email=$2 WHERE id=$3", user.Name, user.Email, id)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Cannot update user",
        })
    }
    return c.JSON(user)
}

func deleteUser(c *fiber.Ctx) error {
    id, err := strconv.Atoi(c.Params("id"))
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid user ID",
        })
    }

    res, err := db.Exec("DELETE FROM person WHERE id=$1", id)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Cannot delete user",
        })
    }

    rowsAffected, err := res.RowsAffected()
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Cannot determine rows affected",
        })
    }
    if rowsAffected == 0 {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "User not found",
        })
    }
    return c.SendStatus(fiber.StatusNoContent)
}