package tests

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/muhammadibnudmk/bookstore-api/handlers"
	"github.com/muhammadibnudmk/bookstore-api/middleware"
	"github.com/muhammadibnudmk/bookstore-api/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const testJWTSecret = "test-secret"

// TestMain provides JWT_SECRET and JWT_EXPIRY for the whole test binary,
// since NewAuthHandler and AuthMiddleware log.Fatal when the secret is empty.
func TestMain(m *testing.M) {
	if err := os.Setenv("JWT_SECRET", testJWTSecret); err != nil {
		log.Fatal(err)
	}
	if err := os.Setenv("JWT_EXPIRY", "1h"); err != nil {
		log.Fatal(err)
	}
	os.Exit(m.Run())
}

// setupAuthTestDB returns a fresh in-memory DB with both Book and User migrated.
func setupAuthTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := setupTestDB(t)
	require.NoError(t, db.AutoMigrate(&models.User{}))
	return db
}

// seedUser inserts a user with the given plaintext password (hashed) and returns it.
func seedUser(t *testing.T, db *gorm.DB, name, email, password string) models.User {
	t.Helper()
	u := models.User{Name: name, Email: email, Password: password}
	require.NoError(t, u.HashPassword())
	require.NoError(t, db.Create(&u).Error)
	return u
}

// newAuthRouter wires the Register and Login routes via AuthHandler.
func newAuthRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := handlers.NewAuthHandler(db)
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)
	return r
}

// newProtectedRouter wires a single protected route guarded by AuthMiddleware.
func newProtectedRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", middleware.AuthMiddleware(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"user_id": c.GetUint("user_id")})
	})
	return r
}

// makeToken builds an HS256 JWT with the given expiry offset (negative => expired).
func makeToken(userID uint, email string, expFromNow time.Duration) string {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     time.Now().Add(expFromNow).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(testJWTSecret))
	return signed
}

type registerResponse struct {
	Data models.User `json:"data"`
}

type loginResponse struct {
	Token string `json:"token"`
}

func doAuthRequest(t *testing.T, r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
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

func TestRegister(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		seedEmail    string // if set, pre-seed a user with this email
		expectedCode int
		wantError    string // non-empty => assert error message
	}{
		{
			name:         "valid data",
			body:         `{"name":"Ibnu","email":"new@test.com","password":"rahasia123"}`,
			expectedCode: http.StatusCreated,
		},
		{
			name:         "duplicate email",
			body:         `{"name":"Ibnu","email":"dup@test.com","password":"rahasia123"}`,
			seedEmail:    "dup@test.com",
			expectedCode: http.StatusConflict,
			wantError:    "email already registered",
		},
		{
			name:         "missing password",
			body:         `{"name":"Ibnu","email":"x@test.com","email_alt":"","password":""}`,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "invalid email format",
			body:         `{"name":"Ibnu","email":"not-an-email","password":"rahasia123"}`,
			expectedCode: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := setupAuthTestDB(t)
			if tc.seedEmail != "" {
				seedUser(t, db, "Existing", tc.seedEmail, "anything")
			}
			r := newAuthRouter(db)

			// Use a clean body for the missing-password case (avoid extra field noise).
			body := tc.body
			if tc.name == "missing password" {
				body = `{"name":"Ibnu","email":"x@test.com"}`
			}

			w := doAuthRequest(t, r, http.MethodPost, "/register", body)

			assert.Equal(t, tc.expectedCode, w.Code)

			if tc.wantError != "" {
				var resp errorResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Contains(t, resp.Error, tc.wantError)
				return
			}

			if tc.expectedCode == http.StatusBadRequest {
				var resp errorResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.NotEmpty(t, resp.Error)
				return
			}

			// 201: verify user data and that password is not leaked.
			assert.NotContains(t, w.Body.String(), "password")
			var resp registerResponse
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			assert.NotZero(t, resp.Data.ID)
			assert.Empty(t, resp.Data.Password)
		})
	}
}

func TestLogin(t *testing.T) {
	const (
		email    = "user@test.com"
		password = "correct-pass"
	)

	tests := []struct {
		name         string
		body         string
		expectedCode int
		wantToken    bool
		wantError    string
	}{
		{
			name:         "valid credentials",
			body:         `{"email":"` + email + `","password":"` + password + `"}`,
			expectedCode: http.StatusOK,
			wantToken:    true,
		},
		{
			name:         "wrong password",
			body:         `{"email":"` + email + `","password":"wrong-pass"}`,
			expectedCode: http.StatusUnauthorized,
			wantError:    "invalid email or password",
		},
		{
			name:         "non-existent email",
			body:         `{"email":"ghost@test.com","password":"some-pass"}`,
			expectedCode: http.StatusUnauthorized,
			wantError:    "invalid email or password",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := setupAuthTestDB(t)
			seedUser(t, db, "Tester", email, password)
			r := newAuthRouter(db)

			w := doAuthRequest(t, r, http.MethodPost, "/login", tc.body)

			assert.Equal(t, tc.expectedCode, w.Code)

			if tc.wantToken {
				var resp loginResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.NotEmpty(t, resp.Token)
			} else {
				var resp errorResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, tc.wantError, resp.Error)
			}
		})
	}
}

func TestProtectedRoute(t *testing.T) {
	validToken := makeToken(42, "who@test.com", time.Hour)
	expiredToken := makeToken(42, "who@test.com", -time.Hour)

	tests := []struct {
		name         string
		authHeader   string // full "Bearer <token>" value; empty => no header
		expectedCode int
	}{
		{"valid token", "Bearer " + validToken, http.StatusOK},
		{"no token", "", http.StatusUnauthorized},
		{"expired token", "Bearer " + expiredToken, http.StatusUnauthorized},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newProtectedRouter()

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tc.expectedCode, w.Code)

			if tc.expectedCode != http.StatusOK {
				var resp errorResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, "unauthorized", resp.Error)
			}
		})
	}
}
