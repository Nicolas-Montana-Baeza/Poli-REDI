package main

import (
	"context"
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/database"
	"poli-redi-api/internal/repositories"
)

func runAt(ctx context.Context, now time.Time) (int64, error) {
	var session, current string

	err := database.DB.QueryRowContext(ctx,
		"SELECT session_user::text, current_user::text",
	).Scan(&session, &current)

	if err != nil {
		return 0, err
	}

	if session != "poliredi_app" || current != "poliredi_app" {
		return 0, errors.New("rol no autorizado")
	}

	return repositories.ExpirePendingGroupReservationsContext(ctx, now)
}

func main() {
	if os.Getenv("RESERVATION_HOUSEKEEPING_ENABLED") != "true" ||
		os.Getenv("MVP_SCOPE") != "mvp3" ||
		strings.TrimSpace(os.Getenv("DATABASE_URL")) == "" {
		log.Fatal("Housekeeping: configuracion incompleta")
	}

	if err := businessclock.Configure(os.Getenv("APP_TIMEZONE")); err != nil {
		log.Fatal("Housekeeping: zona horaria invalida")
	}

	if err := database.Connect(); err != nil {
		log.Fatal("Housekeeping: conexion no disponible")
	}
	defer database.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	defer cancel()

	count, err := runAt(ctx, businessclock.Now())
	if err != nil {
		log.Fatal("Housekeeping: operacion fallida")
	}

	log.Printf("HOUSEKEEPING-PASS cancelled=%d", count)
}
