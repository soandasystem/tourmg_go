package util

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var validSchemaNameRegex = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]{0,62}$`)

// IsValidSchemaName valida que el nombre de esquema sea un identificador SQL seguro para PostgreSQL.
func IsValidSchemaName(schema string) bool {
	return validSchemaNameRegex.MatchString(schema)
}

func SchemaMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		if c.Request.URL.Path == "/api/v3.5/returnflow" || c.Request.URL.Path == "/api/v3.5/token" || c.Request.URL.Path == "/health" || c.Request.URL.Path == "/" || strings.HasPrefix(c.Request.URL.Path, "/swagger") || strings.HasPrefix(c.Request.URL.Path, "/flowpagos") {
			c.Set("schema", "global")
			c.Next()
			return
		}

		schema := c.GetHeader("X-Tenant-Schema")
		if schema == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "schema header required"})
			return
		}
		if !IsValidSchemaName(schema) {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid schema header"})
			return
		}
		c.Set("schema", schema)
		c.Next()
	}
}

func ContextWithSchemaMiddleware(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Leer el schema del header o de c.Get (si ya viene de otro middleware)
		schemaVal, exists := c.Get("schema")
		if !exists {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "schema not found in context"})
			return
		}

		schema, ok := schemaVal.(string)
		if !ok || schema == "" || !IsValidSchemaName(schema) {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid schema format"})
			return
		}

		// Crear un contexto nuevo con timeout y con schema
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		// Muy importante cancelar después de terminar el request
		c.Set("cancelFunc", cancel)

		ctxWithSchema := context.WithValue(ctx, "schema", schema)

		// Reemplazar el contexto original de la request con el nuevo
		c.Request = c.Request.WithContext(ctxWithSchema)

		// Continuar
		c.Next()

		// Cancelar al final de la petición
		cancel()
	}
}

func CreateNewSchema(newSchema string, db *gorm.DB) error {
	if !IsValidSchemaName(newSchema) {
		return fmt.Errorf("nombre de esquema inválido")
	}

	// Crear el nuevo esquema
	err := db.Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", newSchema)).Error
	if err != nil {
		//	log.Fatalf("Error al crear esquema: %v", err)
		return fmt.Errorf("Error al crear esquema: %v", err)
	}

	// Obtener lista de tablas (esto puede variar según GORM)
	var tables []string
	err = db.Table("information_schema.tables").
		Where("table_schema = ? AND table_type = ?", "template", "BASE TABLE").
		Pluck("table_name", &tables).Error
	if err != nil {
		//	log.Fatalf("Error al obtener tablas: %v", err)
		return fmt.Errorf("Error al obtener tablas: %v", err)
	}

	// Copiar cada tabla
	for _, table := range tables {
		if !IsValidSchemaName(table) {
			continue
		}
		err = db.Exec(fmt.Sprintf(`
			CREATE TABLE %s.%s AS 
			SELECT * FROM template.%s
		`, newSchema, table, table)).Error
		if err != nil {
			log.Printf("Error al copiar tabla %s: %v", table, err)
			continue
		}
		fmt.Printf("Tabla %s copiada exitosamente", table)
	}
	return nil
}
