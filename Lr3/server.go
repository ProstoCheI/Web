package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Product struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	PriceText   string `json:"priceText"`
	Image       string `json:"image"`
	ButtonText  string `json:"buttonText"`
}

const productsFile = "products.json"

var (
	products   []Product
	productsMu sync.RWMutex
)

func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func clamp(n, min, max int) int {
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}

func loadProducts() error {
	b, err := os.ReadFile(productsFile)
	if err != nil {
		return err
	}
	var p []Product
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	productsMu.Lock()
	products = p
	productsMu.Unlock()
	return nil
}

func saveProducts() error {
	productsMu.RLock()
	defer productsMu.RUnlock()

	b, err := json.MarshalIndent(products, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(productsFile, b, 0644)
}

func nextIDLocked(p []Product) int {
	maxID := 0
	for _, it := range p {
		if it.ID > maxID {
			maxID = it.ID
		}
	}
	return maxID + 1
}

func findByIDLocked(p []Product, id int) (int, bool) {
	for i := range p {
		if p[i].ID == id {
			return i, true
		}
	}
	return -1, false
}

func main() {
	e := echo.New()

	e.Use(middleware.CORS())

	e.Static("/public", "public")
	e.Static("/assets", "public/assets")

	if err := loadProducts(); err != nil {
		e.Logger.Fatal("Не удалось прочитать products.json: ", err)
	}

	e.GET("/products/all", func(c echo.Context) error {
		productsMu.RLock()
		defer productsMu.RUnlock()
		return c.JSON(http.StatusOK, map[string]interface{}{
			"items": products,
			"total": len(products),
		})
	})

	e.GET("/products", func(c echo.Context) error {
		page := clamp(atoiDefault(c.QueryParam("page"), 1), 1, 1000000)
		limit := clamp(atoiDefault(c.QueryParam("limit"), 3), 1, 100)

		productsMu.RLock()
		defer productsMu.RUnlock()

		total := len(products)
		start := (page - 1) * limit
		if start >= total {
			return c.JSON(http.StatusOK, map[string]interface{}{
				"items": []Product{},
				"total": total,
				"page":  page,
				"limit": limit,
			})
		}
		end := start + limit
		if end > total {
			end = total
		}

		return c.JSON(http.StatusOK, map[string]interface{}{
			"items": products[start:end],
			"total": total,
			"page":  page,
			"limit": limit,
		})
	})

	e.GET("/products/:id", func(c echo.Context) error {
		id := atoiDefault(c.Param("id"), -1)
		if id <= 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "bad id"})
		}

		productsMu.RLock()
		defer productsMu.RUnlock()

		idx, ok := findByIDLocked(products, id)
		if !ok {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}
		return c.JSON(http.StatusOK, products[idx])
	})

	e.POST("/products", func(c echo.Context) error {
		var in Product
		if err := c.Bind(&in); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "bad json"})
		}
		if in.Title == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "title is required"})
		}
		if in.Image == "" {
			in.Image = "/assets/img/t1.jpg"
		}
		if in.ButtonText == "" {
			in.ButtonText = "Оформить"
		}

		productsMu.Lock()
		in.ID = nextIDLocked(products)
		products = append(products, in)
		productsMu.Unlock()

		if err := saveProducts(); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to save"})
		}

		return c.JSON(http.StatusCreated, in)
	})

	e.PUT("/products/:id", func(c echo.Context) error {
		id := atoiDefault(c.Param("id"), -1)
		if id <= 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "bad id"})
		}

		var in Product
		if err := c.Bind(&in); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "bad json"})
		}

		productsMu.Lock()
		idx, ok := findByIDLocked(products, id)
		if !ok {
			productsMu.Unlock()
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}

		if in.Title != "" {
			products[idx].Title = in.Title
		}
		if in.Description != "" {
			products[idx].Description = in.Description
		}
		if in.PriceText != "" {
			products[idx].PriceText = in.PriceText
		}
		if in.Image != "" {
			products[idx].Image = in.Image
		}
		if in.ButtonText != "" {
			products[idx].ButtonText = in.ButtonText
		}

		updated := products[idx]
		productsMu.Unlock()

		if err := saveProducts(); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to save"})
		}

		return c.JSON(http.StatusOK, updated)
	})

	e.DELETE("/products/:id", func(c echo.Context) error {
		id := atoiDefault(c.Param("id"), -1)
		if id <= 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "bad id"})
		}

		productsMu.Lock()
		idx, ok := findByIDLocked(products, id)
		if !ok {
			productsMu.Unlock()
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}

		products = append(products[:idx], products[idx+1:]...)
		productsMu.Unlock()

		if err := saveProducts(); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to save"})
		}

		return c.NoContent(http.StatusNoContent)
	})

	e.Logger.Fatal(e.Start(":1323"))
}

var _ = errors.New