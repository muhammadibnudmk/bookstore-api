package handlers

import "github.com/muhammadibnudmk/bookstore-api/models"

// The types in this file describe response bodies so that the generated
// Swagger specification is accurate (avoiding vague gin.H renderings).

// ErrorResponse is the standard error envelope: {"error": "..."}.
type ErrorResponse struct {
	Error string `json:"error" example:"something went wrong"`
}

// MessageResponse is used for simple message responses.
type MessageResponse struct {
	Message string `json:"message" example:"deleted"`
}

// BookDataResponse wraps a single book in {"data": ...}.
type BookDataResponse struct {
	Data models.Book `json:"data"`
}

// UserDataResponse wraps a single user in {"data": ...} (password excluded).
type UserDataResponse struct {
	Data models.User `json:"data"`
}

// PaginationMeta describes the pagination metadata returned with lists.
type PaginationMeta struct {
	Page  int   `json:"page" example:"1"`
	Limit int   `json:"limit" example:"10"`
	Total int64 `json:"total" example:"42"`
}

// BooksListResponse wraps a paginated list of books with pagination metadata.
type BooksListResponse struct {
	Data []models.Book  `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// TokenResponse is returned by the login endpoint.
type TokenResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIs..."`
}
