package handlers

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/muhammadibnudmk/bookstore-api/models"
	"gorm.io/gorm"
)

// AuthHandler holds the GORM DB and JWT config for auth endpoints.
type AuthHandler struct {
	db        *gorm.DB
	jwtSecret []byte
	jwtExpiry time.Duration
}

// NewAuthHandler constructs an AuthHandler. It reads JWT_SECRET and
// JWT_EXPIRY from the environment; a missing secret is treated as a
// fatal configuration error.
func NewAuthHandler(db *gorm.DB) *AuthHandler {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET is not configured")
	}

	expiry, err := time.ParseDuration(os.Getenv("JWT_EXPIRY"))
	if err != nil || expiry <= 0 {
		expiry = 24 * time.Hour
	}

	return &AuthHandler{
		db:        db,
		jwtSecret: []byte(secret),
		jwtExpiry: expiry,
	}
}

// registerInput is the request body for user registration.
type registerInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// loginInput is the request body for user login.
type loginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Register godoc
// @Summary      Register a new user
// @Description  Creates a new user account and returns the user data (no password).
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input body registerInput true "Registration payload"
// @Success      201 {object} UserDataResponse
// @Failure      400 {object} ErrorResponse "validation error"
// @Failure      409 {object} ErrorResponse "email already registered"
// @Failure      500 {object} ErrorResponse
// @Router       /api/v1/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var input registerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var count int64
	if err := h.db.Model(&models.User{}).Where("email = ?", input.Email).Count(&count).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check email"})
		return
	}
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		return
	}

	user := models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: input.Password,
	}
	if err := user.HashPassword(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	if err := h.db.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": user})
}

// Login godoc
// @Summary      Log in
// @Description  Authenticates a user and returns a signed JWT.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input body loginInput true "Login payload"
// @Success      200 {object} TokenResponse
// @Failure      400 {object} ErrorResponse "validation error"
// @Failure      401 {object} ErrorResponse "invalid email or password"
// @Failure      500 {object} ErrorResponse
// @Router       /api/v1/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var input loginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	err := h.db.Where("email = ?", input.Email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
		return
	}

	if !user.CheckPassword(input.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(h.jwtExpiry).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(h.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": signed})
}
