package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/muhammadibnudmk/bookstore-api/models"
	"gorm.io/gorm"
)

// BookHandler holds the GORM DB connection and exposes Gin handler methods.
type BookHandler struct {
	db *gorm.DB
}

// NewBookHandler constructs a BookHandler with the given DB.
func NewBookHandler(db *gorm.DB) *BookHandler {
	return &BookHandler{db: db}
}

// createBookInput is the request body for creating a book.
type createBookInput struct {
	Title       string   `json:"title" binding:"required"`
	Author      string   `json:"author" binding:"required"`
	ISBN        string   `json:"isbn" binding:"required"`
	Price       *float64 `json:"price" binding:"required"`
	Stock       int      `json:"stock"`
	Description string   `json:"description"`
}

// updateBookInput is the request body for partially updating a book.
type updateBookInput struct {
	Title       string  `json:"title"`
	Author      string  `json:"author"`
	ISBN        string  `json:"isbn"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	Description string  `json:"description"`
}

// parseID extracts the "id" route param as uint, writing a 400 response on failure.
func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return 0, false
	}
	return uint(id), true
}

// GetBooks godoc
// @Summary      List books
// @Description  Returns a paginated list of books.
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        page   query int false "Page number" default(1) minimum(1)
// @Param        limit  query int false "Page size"  default(10) minimum(1)
// @Success      200 {object} BooksListResponse
// @Failure      400 {object} ErrorResponse "invalid pagination"
// @Failure      500 {object} ErrorResponse
// @Router       /api/v1/books [get]
func (h *BookHandler) GetBooks(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page"})
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
		return
	}
	offset := (page - 1) * limit

	var books []models.Book
	if err := h.db.Offset(offset).Limit(limit).Find(&books).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch books"})
		return
	}

	var total int64
	if err := h.db.Model(&models.Book{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to count books"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": books,
		"meta": gin.H{"page": page, "limit": limit, "total": total},
	})
}

// GetBook godoc
// @Summary      Get a book
// @Description  Returns a single book by ID.
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id path int true "Book ID"
// @Success      200 {object} BookDataResponse
// @Failure      400 {object} ErrorResponse "invalid id"
// @Failure      404 {object} ErrorResponse "book not found"
// @Failure      500 {object} ErrorResponse
// @Router       /api/v1/books/{id} [get]
func (h *BookHandler) GetBook(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var book models.Book
	err := h.db.First(&book, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch book"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": book})
}

// CreateBook godoc
// @Summary      Create a book
// @Description  Creates a new book (requires authentication).
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        input body createBookInput true "Book to create"
// @Success      201 {object} BookDataResponse
// @Failure      400 {object} ErrorResponse "validation error"
// @Failure      401 {object} ErrorResponse "unauthorized"
// @Failure      409 {object} ErrorResponse "ISBN already exists"
// @Failure      500 {object} ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/books [post]
func (h *BookHandler) CreateBook(c *gin.Context) {
	var input createBookInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	book := models.Book{
		Title:       input.Title,
		Author:      input.Author,
		ISBN:        input.ISBN,
		Price:       *input.Price,
		Stock:       input.Stock,
		Description: input.Description,
	}

	if err := h.db.Create(&book).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			c.JSON(http.StatusConflict, gin.H{"error": "ISBN already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create book"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": book})
}

// UpdateBook godoc
// @Summary      Update a book
// @Description  Partially updates a book by ID (requires authentication). Only non-zero fields are applied.
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id    path int             true "Book ID"
// @Param        input body updateBookInput true "Fields to update"
// @Success      200 {object} BookDataResponse
// @Failure      400 {object} ErrorResponse "invalid id or body"
// @Failure      401 {object} ErrorResponse "unauthorized"
// @Failure      404 {object} ErrorResponse "book not found"
// @Failure      409 {object} ErrorResponse "ISBN already exists"
// @Failure      500 {object} ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/books/{id} [put]
func (h *BookHandler) UpdateBook(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var book models.Book
	err := h.db.First(&book, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch book"})
		return
	}

	var input updateBookInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.db.Model(&book).Updates(input).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			c.JSON(http.StatusConflict, gin.H{"error": "ISBN already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update book"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": book})
}

// DeleteBook godoc
// @Summary      Delete a book
// @Description  Deletes a book by ID (requires authentication).
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id path int true "Book ID"
// @Success      200 {object} MessageResponse
// @Failure      400 {object} ErrorResponse "invalid id"
// @Failure      401 {object} ErrorResponse "unauthorized"
// @Failure      404 {object} ErrorResponse "book not found"
// @Failure      500 {object} ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/books/{id} [delete]
func (h *BookHandler) DeleteBook(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	result := h.db.Delete(&models.Book{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete book"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
