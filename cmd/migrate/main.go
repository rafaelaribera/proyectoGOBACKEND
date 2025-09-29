// cmd/migrate/main.go
package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"inventario/internal/db"
)

func main() {
	// 1. Manejo de Errores para godotenv.Load()
	err := godotenv.Load()
	if err != nil {
		// Si el archivo no se carga, el error es fatal.
		// Esto puede pasar si el archivo .env no está en la raíz.
		log.Fatal("ERROR FATAL: No se pudo cargar el archivo .env. Asegúrate de que exista en la raíz.")
	}

	// 2. VERIFICAR la URL ANTES de usarla
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("ERROR FATAL: La variable DATABASE_URL está vacía. Revisa el archivo .env.")
	}

	// 3. Conexión a la DB
	pool, err := db.NewPool(dbURL)
	if err != nil {
		log.Fatal("Error al conectar con la base de datos usando la URL:", err)
	}
	defer pool.Close()

	// 4. Ejecutar migraciones
	if err := db.RunMigrations(context.Background(), pool); err != nil {
		log.Fatal("Error en la ejecución de migraciones:", err)
	}
	log.Println("Migrations applied successfully")
}
