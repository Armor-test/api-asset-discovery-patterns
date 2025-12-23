/**
 * Echo Framework Routes - Reports Domain
 * Demonstrates all Echo route patterns supported by API Asset Discovery
 */

package main

import (
	"github.com/labstack/echo/v4"
	"net/http"
)

func setupEchoRoutes() *echo.Echo {
	e := echo.New()

	// Pattern 1: e.GET()
	e.GET("/reports", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{})
	})

	// Pattern 2: e.POST()
	e.POST("/reports", func(c echo.Context) error {
		return c.JSON(http.StatusCreated, map[string]interface{}{})
	})

	// Pattern 3: Path parameters
	e.GET("/reports/:id", func(c echo.Context) error {
		id := c.Param("id")
		return c.JSON(http.StatusOK, map[string]interface{}{"id": id})
	})

	// Pattern 4: e.PUT()
	e.PUT("/reports/:id", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{})
	})

	// Pattern 5: e.DELETE()
	e.DELETE("/reports/:id", func(c echo.Context) error {
		return c.NoContent(http.StatusNoContent)
	})

	// Pattern 6: e.PATCH()
	e.PATCH("/reports/:id", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{})
	})

	return e
}

func main() {
	e := setupEchoRoutes()
	e.Logger.Fatal(e.Start(":8080"))
}
