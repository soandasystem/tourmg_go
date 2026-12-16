package config

import (
	"reflect"
	"testing"
)

func TestReadConfig_CORSAllowedOrigins(t *testing.T) {
	t.Run("usa CORS_ALLOWED_ORIGINS desde entorno y limpia espacios o comillas", func(t *testing.T) {
		t.Setenv("CORS_ALLOWED_ORIGINS", ` "https://*.tourmanager.cl, https://tourmanager.cl, http://localhost:*" `)

		cfg, err := ReadConfig("1.0.0", "dev", 8080, "postgres", "dsn")
		if err != nil {
			t.Fatalf("ReadConfig() error = %v", err)
		}

		want := []string{
			"https://*.tourmanager.cl",
			"https://tourmanager.cl",
			"http://localhost:*",
		}
		if !reflect.DeepEqual(cfg.CORSAllowedOrigins, want) {
			t.Fatalf("CORSAllowedOrigins = %v, want %v", cfg.CORSAllowedOrigins, want)
		}
	})

	t.Run("usa fallback de produccion cuando CORS_ALLOWED_ORIGINS esta vacia", func(t *testing.T) {
		t.Setenv("CORS_ALLOWED_ORIGINS", "")

		cfg, err := ReadConfig("1.0.0", "dev", 8080, "postgres", "dsn")
		if err != nil {
			t.Fatalf("ReadConfig() error = %v", err)
		}

		want := []string{
			"https://*.tourmanager.cl",
			"https://tourmanager.cl",
		}
		if !reflect.DeepEqual(cfg.CORSAllowedOrigins, want) {
			t.Fatalf("CORSAllowedOrigins = %v, want %v", cfg.CORSAllowedOrigins, want)
		}
	})
}
