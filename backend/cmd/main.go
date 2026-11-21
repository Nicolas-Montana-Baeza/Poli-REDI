package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"poli-redi-api/internal/adminbridge"
	"poli-redi-api/internal/appscope"
	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/database"
	"poli-redi-api/internal/routes"

	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	loadEnv()

	if err := businessclock.Configure(os.Getenv("APP_TIMEZONE")); err != nil {
		log.Fatal(sec005StartupErrorMessage("businessclock", err))
	}

	if err := database.Connect(); err != nil {
		log.Fatal(sec005StartupErrorMessage("postgres", err))
	}

	defer database.Close()

	// SEC-006: MVP3 y FULL solo pueden registrar mutaciones
	// administrativas mediante el bridge aislado.
	secureAdminRoutes := appscope.HasMVP3()
	var secureAdminBridge *adminbridge.Bridge

	if secureAdminRoutes {
		bridge, err := newSEC006BridgeFromEnv(os.Getenv)
		if err != nil || bridge == nil {
			log.Fatal("SEC006 startup: bridge no configurado")
		}

		if err := database.CheckSEC006BridgeStartup(
			context.Background(), database.DB,
		); err != nil {
			log.Fatal(sec005StartupErrorMessage(
				"sec006-bridge-readiness", err,
			))
		}

		secureAdminBridge = bridge
	} else {
		// Mantener el comportamiento conservador original
		// para MVP1 y MVP2.
		if err := database.CheckSEC006AdminStartup(
			context.Background(), database.DB,
		); err != nil {
			log.Fatal(sec005StartupErrorMessage(
				"sec006-admin-legacy-guard", err,
			))
		}
	}

	app := sec005NewApp()

	app.Use(cors.New(cors.Config{
		AllowOrigins: envOrDefault("CORS_ALLOWED_ORIGINS", "http://localhost:5173"),
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization, X-Dev-Auth-Email, X-Dev-Auth-Name, X-Dev-Reset-Rut, x-dev-auth-email, x-dev-auth-name, x-dev-reset-rut",
	}))

	if secureAdminRoutes {
		routes.RegisterRoutesWithSEC006Bridge(
			app, secureAdminBridge,
		)
	} else {
		routes.RegisterRoutes(app)
	}

	port := os.Getenv("PORT")

	if port == "" {
		port = "3000"
	}

	log.Println("Servidor iniciado en http://localhost:" + port)

	log.Fatal(app.Listen(":" + port))
}

// sec005StartupErrorMessage omite el contenido del error.
// component debe ser un identificador constante definido en codigo.
func sec005StartupErrorMessage(component string, err error) string {
	return fmt.Sprintf(
		"SEC-005 startup failure component=%s error_type=%T",
		component, err,
	)
}

func envOrDefault(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}

func loadEnv() {
	_, currentFile, _, ok := runtime.Caller(0)
	var lastErr error

	paths := []string{
		".env",
		"backend/.env",
		"../backend/.env",
		"../.env",
	}

	if ok {
		backendDir := filepath.Dir(filepath.Dir(currentFile))
		paths = append([]string{filepath.Join(backendDir, ".env")}, paths...)
	}

	for _, path := range paths {
		if err := godotenv.Load(path); err == nil {
			log.Println("Variables de entorno cargadas desde", path)
			return
		} else {
			lastErr = err
		}
	}

	if lastErr == nil {
		lastErr = errors.New("sin detalle de error")
	}

	log.Println("No se pudo cargar archivo .env; usando variables del sistema")
}
