package util

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestIsValidSchemaName(t *testing.T) {
	valid := []string{
		"global",
		"demotravel",
		"agencia_1",
		"_private",
		strings.Repeat("a", 63),
	}
	for _, s := range valid {
		if !IsValidSchemaName(s) {
			t.Errorf("IsValidSchemaName(%q) = false, want true", s)
		}
	}

	invalid := []string{
		"",
		"1abc",
		"demo-travel",
		"public; DROP TABLE users;--",
		"public, pg_catalog",
		"public' OR '1'='1",
		"demotravel ",
		" demotravel",
		"schema.name",
		strings.Repeat("a", 64),
	}
	for _, s := range invalid {
		if IsValidSchemaName(s) {
			t.Errorf("IsValidSchemaName(%q) = true, want false", s)
		}
	}
}

func TestSchemaMiddleware_RejectsSQLInjection(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(SchemaMiddleware())
	r.Use(ContextWithSchemaMiddleware(5 * time.Second))
	r.POST("/api/v3.5/login", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	t.Run("acepta schema valido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v3.5/login", nil)
		req.Header.Set("X-Tenant-Schema", "demotravel")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
		}
	})

	t.Run("rechaza intento de SQL injection en X-Tenant-Schema", func(t *testing.T) {
		for _, payload := range []string{
			"public; SELECT 1;--",
			"public, public",
			"demotravel' OR '1'='1",
			"demotravel--",
		} {
			req := httptest.NewRequest(http.MethodPost, "/api/v3.5/login", nil)
			req.Header.Set("X-Tenant-Schema", payload)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("payload %q: status = %d, want %d", payload, w.Code, http.StatusBadRequest)
			}
		}
	})
}
