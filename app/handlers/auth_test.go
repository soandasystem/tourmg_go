package handlers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"tourmanager/config"
	"tourmanager/core/models"
	"tourmanager/core/ports"
	"tourmanager/util"

	"github.com/gin-gonic/gin"
)

type stubUsersService struct {
	ports.UsersService
	called bool
}

func (s *stubUsersService) GetAll(ctx context.Context, filter map[string]interface{}) (*models.UsersListResponse, error) {
	s.called = true
	return &models.UsersListResponse{}, nil
}

type stubCursoService struct {
	ports.CursoService
	called bool
}

func (s *stubCursoService) GetAll(ctx context.Context, filter map[string]interface{}) (*models.CursoListResponse, error) {
	s.called = true
	return &models.CursoListResponse{}, nil
}

type stubSaleService struct {
	ports.SaleService
	called bool
}

func (s *stubSaleService) GetAll(ctx context.Context, filter map[string]interface{}) (*models.SaleListResponse, error) {
	s.called = true
	return &models.SaleListResponse{}, nil
}

func setupAuthTestRouter(userSvc ports.UsersService, cursoSvc ports.CursoService, saleSvc ports.SaleService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(util.SchemaMiddleware())
	r.Use(util.ContextWithSchemaMiddleware(5 * time.Second))
	SetAuthRoutes(context.Background(), config.Config{}, r, nil, userSvc, cursoSvc, saleSvc)
	return r
}

func TestLoginHandler_SecurityValidation(t *testing.T) {
	t.Run("rechaza inyeccion en X-Tenant-Schema antes de llegar al servicio", func(t *testing.T) {
		userSvc := &stubUsersService{}
		r := setupAuthTestRouter(userSvc, &stubCursoService{}, &stubSaleService{})

		body := `{"login_type":"user","username":"admin","password":"123"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v3.5/login", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Tenant-Schema", "public; DROP TABLE users;--")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
		}
		if userSvc.called {
			t.Fatalf("no debió llamar a userSvc con schema inválido")
		}
	})

	t.Run("rechaza credenciales vacias en login de usuario", func(t *testing.T) {
		userSvc := &stubUsersService{}
		r := setupAuthTestRouter(userSvc, &stubCursoService{}, &stubSaleService{})

		for _, body := range []string{
			`{"login_type":"user","username":"","password":"123"}`,
			`{"login_type":"user","username":"   ","password":"123"}`,
			`{"login_type":"user","username":"admin","password":""}`,
		} {
			req := httptest.NewRequest(http.MethodPost, "/api/v3.5/login", bytes.NewBufferString(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Tenant-Schema", "demotravel")

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("body %s: status = %d, want %d", body, w.Code, http.StatusBadRequest)
			}
			if userSvc.called {
				t.Fatalf("no debió consultar userSvc con credenciales vacías: %s", body)
			}
		}
	})

	t.Run("rechaza credenciales vacias en login de curso y access_code", func(t *testing.T) {
		cursoSvc := &stubCursoService{}
		saleSvc := &stubSaleService{}
		r := setupAuthTestRouter(&stubUsersService{}, cursoSvc, saleSvc)

		reqCurso := httptest.NewRequest(http.MethodPost, "/api/v3.5/login", bytes.NewBufferString(`{"login_type":"course","rutapod":"12345678-9","password":""}`))
		reqCurso.Header.Set("Content-Type", "application/json")
		reqCurso.Header.Set("X-Tenant-Schema", "demotravel")
		wCurso := httptest.NewRecorder()
		r.ServeHTTP(wCurso, reqCurso)
		if wCurso.Code != http.StatusBadRequest || cursoSvc.called {
			t.Fatalf("curso vacío: status=%d called=%v", wCurso.Code, cursoSvc.called)
		}

		reqAccess := httptest.NewRequest(http.MethodPost, "/api/v3.5/login", bytes.NewBufferString(`{"login_type":"access_code","access_code":"  "}`))
		reqAccess.Header.Set("Content-Type", "application/json")
		reqAccess.Header.Set("X-Tenant-Schema", "demotravel")
		wAccess := httptest.NewRecorder()
		r.ServeHTTP(wAccess, reqAccess)
		if wAccess.Code != http.StatusBadRequest || saleSvc.called {
			t.Fatalf("access_code vacío: status=%d called=%v", wAccess.Code, saleSvc.called)
		}
	})
}
