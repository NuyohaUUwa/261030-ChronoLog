package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"chronolog/server/internal/config"
)

func setupCORSTestRouter(allowedOrigins []string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(newCORSMiddleware(allowedOrigins))
	r.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	return r
}

func TestCORSMiddleware_AllowsCapacitorOrigins(t *testing.T) {
	t.Setenv("CHRONOLOG_CONFIG", filepath.Join("..", "config", "config.example.yaml"))
	t.Setenv("JWT_SECRET", "cors-unit-test-secret-value")

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("加载 config.example.yaml 失败: %v", err)
	}

	router := setupCORSTestRouter(cfg.Server.AllowedOrigins)
	capacitorOrigins := []string{
		"https://localhost",
		"http://localhost",
		"capacitor://localhost",
	}

	for _, origin := range capacitorOrigins {
		t.Run("OPTIONS_"+origin, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, "/api/v1/health", nil)
			req.Header.Set("Origin", origin)
			req.Header.Set("Access-Control-Request-Method", http.MethodGet)
			req.Header.Set("Access-Control-Request-Headers", "Authorization, Content-Type")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusNoContent {
				t.Fatalf("预期预检状态码 204，实际 %d", w.Code)
			}
			if got := w.Header().Get("Access-Control-Allow-Origin"); got != origin {
				t.Fatalf("预期 Access-Control-Allow-Origin=%q，实际 %q", origin, got)
			}
			if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
				t.Fatalf("预期 Access-Control-Allow-Credentials=true，实际 %q", got)
			}
			if got := w.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(got, "GET") || !strings.Contains(got, "POST") {
				t.Fatalf("Access-Control-Allow-Methods 缺少预期方法: %q", got)
			}
			if got := w.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "Authorization") {
				t.Fatalf("Access-Control-Allow-Headers 缺少 Authorization: %q", got)
			}
		})

		t.Run("GET_"+origin, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
			req.Header.Set("Origin", origin)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("预期普通请求状态码 200，实际 %d", w.Code)
			}
			if got := w.Header().Get("Access-Control-Allow-Origin"); got != origin {
				t.Fatalf("预期 Access-Control-Allow-Origin=%q，实际 %q", origin, got)
			}
			if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
				t.Fatalf("预期 Access-Control-Allow-Credentials=true，实际 %q", got)
			}
		})
	}
}

func TestCORSMiddleware_RejectsUnauthorizedOrigin(t *testing.T) {
	t.Setenv("CHRONOLOG_CONFIG", filepath.Join("..", "config", "config.example.yaml"))
	t.Setenv("JWT_SECRET", "cors-unit-test-secret-value")

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("加载 config.example.yaml 失败: %v", err)
	}

	router := setupCORSTestRouter(cfg.Server.AllowedOrigins)
	disallowedOrigin := "https://evil.example"

	t.Run("OPTIONS_rejected_403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/health", nil)
		req.Header.Set("Origin", disallowedOrigin)
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Fatalf("预期未授权预检返回 403，实际 %d", w.Code)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("未授权 Origin 不得回显 Access-Control-Allow-Origin，实际 %q", got)
		}
	})

	t.Run("GET_no_cors_headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		req.Header.Set("Origin", disallowedOrigin)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("未授权 Origin 普通请求不得回显 Access-Control-Allow-Origin，实际 %q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "" {
			t.Fatalf("未授权 Origin 不得返回 Access-Control-Allow-Credentials，实际 %q", got)
		}
	})
}

func TestConfigLoad_DefaultAllowedOriginsPreservedWhenOmitted(t *testing.T) {
	tmpConfig := filepath.Join(t.TempDir(), "minimal.yaml")
	if err := os.WriteFile(tmpConfig, []byte("server:\n  address: \"127.0.0.1:8080\"\n"), 0600); err != nil {
		t.Fatalf("写入临时配置失败: %v", err)
	}

	t.Setenv("CHRONOLOG_CONFIG", tmpConfig)
	t.Setenv("JWT_SECRET", "cors-unit-test-secret-value")

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("加载最小配置失败: %v", err)
	}

	originSet := make(map[string]bool, len(cfg.Server.AllowedOrigins))
	for _, o := range cfg.Server.AllowedOrigins {
		originSet[o] = true
	}
	for _, want := range []string{"http://localhost", "https://localhost", "capacitor://localhost"} {
		if !originSet[want] {
			t.Fatalf("未配置 allowed_origins 时应保留默认白名单项 %q，实际: %v", want, cfg.Server.AllowedOrigins)
		}
	}
}
