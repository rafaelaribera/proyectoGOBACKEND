package main

import (
	"context"
	"inventario/internal/db"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors" // ¡Importa CORS!
	"github.com/joho/godotenv"
	httpx "inventario/internal/http"
)

func main() {
	// Aunque no se usará la variable de entorno, es buena práctica cargar el .env
	_ = godotenv.Load()

	// 1. URL TEMPORAL FIJA (Mantener hasta que se resuelva la carga de .env)
	const workingDBURL = "postgres://postgres:root@localhost:5432/postgres?sslmode=disable"

	pool, err := db.NewPool(workingDBURL)
	if err != nil {
		log.Fatal("ERROR FATAL AL CONECTAR CON LA DB:", err)
	}
	defer pool.Close()

	r := chi.NewRouter()

	// 2. CONFIGURACIÓN DEL MIDDLEWARE CORS
	r.Use(cors.Handler(cors.Options{
		// Permite peticiones SOLO desde tu frontend
		AllowedOrigins: []string{"http://localhost:3000"},
		// Métodos esenciales para un API REST
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		// Cabeceras que el frontend puede enviar
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// 3. Registro de Rutas
	httpx.RegisterRoutes(r, pool)

	srv := &http.Server{
		Addr:              ":" + getenv("PORT", "8080"), // Puerto por defecto 8080
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Println("API listening on", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	// ... código de manejo de señales ...
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}
	log.Println("Server gracefully stopped.")
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
