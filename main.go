package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

var links = map[string]string{
	"test": "https://example.com",
}

func setupRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/healthz", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	r.GET("/:code", func(c *gin.Context) {
		code := c.Param("code")
		link, exists := links[code]
		if !exists {
			c.String(http.StatusNotFound, "code not found")
			return
		}
		c.Redirect(http.StatusFound, link)
	})

	return r
}

func main() {
	var dbURL = os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set!")
	}
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal(err)
	}

	r := setupRouter()

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
