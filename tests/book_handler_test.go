package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/muhammadibnudmk/bookstore-api/handlers"
	"github.com/muhammadibnudmk/bookstore-api/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// setupTestDB returns a fresh in-memory SQLite DB with the Book model migrated.
// Each test gets its own isolated DB; the connection is closed via t.Cleanup.
func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.Book{}))
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

// newTestRouter wires only the book routes, avoiding AuthHandler's JWT_SECRET
// dependency so BookHandler logic is tested in isolation.
func newTestRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := handlers.NewBookHandler(db)
	r.GET("/api/v1/books", h.GetBooks)
	r.GET("/api/v1/books/:id", h.GetBook)
	r.POST("/api/v1/books", h.CreateBook)
	r.PUT("/api/v1/books/:id", h.UpdateBook)
	r.DELETE("/api/v1/books/:id", h.DeleteBook)
	return r
}

// seedBook inserts one book (with optional field overrides) and returns it.
func seedBook(t *testing.T, db *gorm.DB, overrides models.Book) models.Book {
	t.Helper()
	book := models.Book{
		Title:  "Default Title",
		Author: "Default Author",
		ISBN:   "0000000000",
		Price:  9.99,
		Stock:  10,
	}
	if overrides.Title != "" {
		book.Title = overrides.Title
	}
	if overrides.Author != "" {
		book.Author = overrides.Author
	}
	if overrides.ISBN != "" {
		book.ISBN = overrides.ISBN
	}
	if overrides.Price != 0 {
		book.Price = overrides.Price
	}
	if overrides.Stock != 0 {
		book.Stock = overrides.Stock
	}
	if overrides.Description != "" {
		book.Description = overrides.Description
	}
	require.NoError(t, db.Create(&book).Error)
	return book
}

// seedBooks inserts n books and returns the slice.
func seedBooks(t *testing.T, db *gorm.DB, n int) []models.Book {
	t.Helper()
	books := make([]models.Book, 0, n)
	for i := 0; i < n; i++ {
		b := seedBook(t, db, models.Book{
			Title: "Book " + strconv.Itoa(i),
			ISBN:  "isbn-" + strconv.Itoa(i),
			Price: float64(i + 1),
		})
		books = append(books, b)
	}
	return books
}

// Response decoder shapes.
type singleBookResponse struct {
	Data models.Book `json:"data"`
}

type listBooksResponse struct {
	Data []models.Book `json:"data"`
	Meta struct {
		Page  int   `json:"page"`
		Limit int   `json:"limit"`
		Total int64 `json:"total"`
	} `json:"meta"`
}

type messageResponse struct {
	Message string `json:"message"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func doRequest(t *testing.T, r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestGetBooks(t *testing.T) {
	tests := []struct {
		name         string
		query        string
		seedCount    int
		expectedCode int
		expectedLen  int
		expectedPage int
		expectedLmt  int
		expectedTot  int64
	}{
		{"default pagination", "", 12, http.StatusOK, 10, 1, 10, 12},
		{"custom limit", "?limit=5", 12, http.StatusOK, 5, 1, 5, 12},
		{"page 2", "?page=2&limit=5", 12, http.StatusOK, 5, 2, 5, 12},
		{"page 3 remainder", "?page=3&limit=5", 12, http.StatusOK, 2, 3, 5, 12},
		{"invalid page zero", "?page=0", 12, http.StatusBadRequest, 0, 0, 0, 0},
		{"invalid limit negative", "?limit=-1", 12, http.StatusBadRequest, 0, 0, 0, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := setupTestDB(t)
			if tc.seedCount > 0 {
				seedBooks(t, db, tc.seedCount)
			}
			r := newTestRouter(db)

			path := "/api/v1/books" + tc.query
			w := doRequest(t, r, http.MethodGet, path, "")

			assert.Equal(t, tc.expectedCode, w.Code)

			if tc.expectedCode == http.StatusOK {
				var resp listBooksResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, tc.expectedLen, len(resp.Data))
				assert.Equal(t, tc.expectedPage, resp.Meta.Page)
				assert.Equal(t, tc.expectedLmt, resp.Meta.Limit)
				assert.Equal(t, tc.expectedTot, resp.Meta.Total)
			}
		})
	}
}

func TestGetBook(t *testing.T) {
	tests := []struct {
		name        string
		id          string // empty => use the seeded book's ID
		expectFound bool
	}{
		{"valid id", "", true},
		{"non-existent id", "999", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := setupTestDB(t)
			seeded := seedBook(t, db, models.Book{Title: "Target"})
			r := newTestRouter(db)

			id := tc.id
			if id == "" {
				id = strconv.FormatUint(uint64(seeded.ID), 10)
			}

			w := doRequest(t, r, http.MethodGet, "/api/v1/books/"+id, "")

			if tc.expectFound {
				assert.Equal(t, http.StatusOK, w.Code)
				var resp singleBookResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, seeded.ID, resp.Data.ID)
				assert.Equal(t, "Target", resp.Data.Title)
			} else {
				assert.Equal(t, http.StatusNotFound, w.Code)
				var resp errorResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, "book not found", resp.Error)
			}
		})
	}
}

func TestCreateBook(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		expectedCode int
		wantError    bool
	}{
		{
			name:         "valid data",
			body:         `{"title":"New Book","author":"Author","isbn":"111","price":19.99}`,
			expectedCode: http.StatusCreated,
		},
		{
			name:         "missing title",
			body:         `{"author":"Author","isbn":"111","price":19.99}`,
			expectedCode: http.StatusBadRequest,
			wantError:    true,
		},
		{
			name:         "missing price",
			body:         `{"title":"New Book","author":"Author","isbn":"111"}`,
			expectedCode: http.StatusBadRequest,
			wantError:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := setupTestDB(t)
			r := newTestRouter(db)

			w := doRequest(t, r, http.MethodPost, "/api/v1/books", tc.body)

			assert.Equal(t, tc.expectedCode, w.Code)
			if tc.wantError {
				var resp errorResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.NotEmpty(t, resp.Error)
			} else {
				var resp singleBookResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.NotZero(t, resp.Data.ID)
				assert.Equal(t, "New Book", resp.Data.Title)
			}
		})
	}
}

func TestUpdateBook(t *testing.T) {
	tests := []struct {
		name          string
		id            string // empty => use the seeded book's ID
		body          string
		expectFound   bool
		expectedTitle string
	}{
		{
			name:          "valid update",
			id:            "",
			body:          `{"title":"Updated"}`,
			expectFound:   true,
			expectedTitle: "Updated",
		},
		{
			name:        "non-existent",
			id:          "999",
			body:        `{"title":"Updated"}`,
			expectFound: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := setupTestDB(t)
			seeded := seedBook(t, db, models.Book{Title: "Original"})
			r := newTestRouter(db)

			id := tc.id
			if id == "" {
				id = strconv.FormatUint(uint64(seeded.ID), 10)
			}

			w := doRequest(t, r, http.MethodPut, "/api/v1/books/"+id, tc.body)

			if tc.expectFound {
				assert.Equal(t, http.StatusOK, w.Code)
				var resp singleBookResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, tc.expectedTitle, resp.Data.Title)
			} else {
				assert.Equal(t, http.StatusNotFound, w.Code)
				var resp errorResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, "book not found", resp.Error)
			}
		})
	}
}

func TestDeleteBook(t *testing.T) {
	tests := []struct {
		name        string
		id          string // empty => use the seeded book's ID
		expectFound bool
	}{
		{"valid delete", "", true},
		{"non-existent", "999", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := setupTestDB(t)
			seeded := seedBook(t, db, models.Book{Title: "To Delete"})
			r := newTestRouter(db)

			id := tc.id
			if id == "" {
				id = strconv.FormatUint(uint64(seeded.ID), 10)
			}

			w := doRequest(t, r, http.MethodDelete, "/api/v1/books/"+id, "")

			if tc.expectFound {
				assert.Equal(t, http.StatusOK, w.Code)
				var resp messageResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, "deleted", resp.Message)
			} else {
				assert.Equal(t, http.StatusNotFound, w.Code)
				var resp errorResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, "book not found", resp.Error)
			}
		})
	}
}
