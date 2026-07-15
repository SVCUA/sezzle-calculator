package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"sezzle-calculator/internal/services"
)

func TestCalculateSuccess(t *testing.T) {

	gin.SetMode(gin.TestMode)

	router := gin.Default()

	service := services.NewCalculatorService()

	handler := NewCalculatorHandler(service)

	router.POST(
		"/api/v1/calculate",
		handler.Calculate,
	)

	body := []byte(`{
		"operation":"add",
		"a":10,
		"b":5
	}`)

	req, err := http.NewRequest(
		http.MethodPost,
		"/api/v1/calculate",
		bytes.NewBuffer(body),
	)

	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(
		recorder,
		req,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			recorder.Code,
		)
	}
}
