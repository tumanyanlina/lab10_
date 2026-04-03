package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupRouter() *gin.Engine {
	r := gin.New()
	r.GET("/ping", getPing)
	r.GET("/health", getHealth)
	r.POST("/user", postUser)
	r.POST("/token", func(c *gin.Context) {
		var req struct {
			Username string `json:"username" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		token, _ := generateToken(req.Username)
		c.JSON(http.StatusOK, gin.H{"token": token})
	})
	r.GET("/protected", authMiddleware(), func(c *gin.Context) {
		username, _ := c.Get("username")
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to protected area",
			"user":    username,
		})
	})
	return r
}

func TestPing(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/ping", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "pong")
}

func TestHealth(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
}

func TestPostUserValid(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	body := `{"name":"Иван","email":"ivan@example.com","age":25}`
	req, _ := http.NewRequest("POST", "/user", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "valid user")
}

func TestPostUserInvalidAge(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	body := `{"name":"Иван","email":"ivan@example.com","age":16}`
	req, _ := http.NewRequest("POST", "/user", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "gte")
}

func TestPostUserInvalidEmail(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	body := `{"name":"Иван","email":"notemail","age":25}`
	req, _ := http.NewRequest("POST", "/user", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "email")
}

func TestPostTokenValid(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	body := `{"username":"lina"}`
	req, _ := http.NewRequest("POST", "/token", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "token")
}

func TestProtectedWithoutToken(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestProtectedWithValidToken(t *testing.T) {
	router := setupRouter()
	
	w := httptest.NewRecorder()
	body := `{"username":"lina"}`
	req, _ := http.NewRequest("POST", "/token", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	
	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	token := resp["token"]
	
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Welcome to protected area")
}