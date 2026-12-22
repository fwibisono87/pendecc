package main

import (
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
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
	r := setupRouter()

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
