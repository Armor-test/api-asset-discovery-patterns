/**
 * Gin Framework Routes - Notifications Domain
 * Demonstrates all Gin route patterns supported by API Asset Discovery
 */

package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func setupGinRoutes() *gin.Engine {
	r := gin.Default()

	// Pattern 1: r.GET()
	r.GET("/notifications", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{})
	})

	// Pattern 2: r.POST()
	r.POST("/notifications", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{})
	})

	// Pattern 3: Path parameters
	r.GET("/notifications/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(http.StatusOK, gin.H{"id": id})
	})

	// Pattern 4: r.PUT()
	r.PUT("/notifications/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{})
	})

	// Pattern 5: r.DELETE()
	r.DELETE("/notifications/:id", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	// Pattern 6: r.PATCH()
	r.PATCH("/notifications/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{})
	})

	return r
}

func main() {
	r := setupGinRoutes()
	r.Run(":8080")
}
