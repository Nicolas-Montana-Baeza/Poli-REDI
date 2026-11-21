package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"poli-redi-api/internal/adminexecutor"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if err := run(); err != nil {
		// No registrar DSN, token, error de PostgreSQL
		// ni contenido de respuestas de Microsoft Entra.
		log.Fatal("SEC006: ejecutor administrativo no disponible")
	}
}

func run() error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}

	lifetime, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	return runWithVerifier(
		lifetime,
		cfg,
		func(
			ctx context.Context,
			tenantID, executorID, publicID, authorizedID string,
		) (adminexecutor.Verifier, error) {
			return adminexecutor.NewInstitutionalJWKSVerifier(
				ctx, tenantID, executorID, publicID, authorizedID,
			)
		},
		nil,
	)
}

// runWithVerifier permite probar el arranque sin acceder
// a Microsoft Entra. Produccion llama exclusivamente
// al verificador institucional indicado en run().
func runWithVerifier(
	lifetime context.Context,
	cfg config,
	makeVerifier func(
		context.Context,
		string, string, string, string,
	) (adminexecutor.Verifier, error),
	listener net.Listener,
) error {
	if lifetime == nil || lifetime.Err() != nil ||
		makeVerifier == nil {
		return errConfiguration
	}

	// Comprobar el par TLS antes de conectar a la base
	// o inicializar la descarga institucional de JWKS.
	if _, err := tls.LoadX509KeyPair(
		cfg.tlsCertFile,
		cfg.tlsKeyFile,
	); err != nil {
		return errConfiguration
	}

	db, err := sql.Open("pgx", cfg.databaseURL)
	if err != nil {
		return errConfiguration
	}
	defer db.Close()

	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(20 * time.Minute)

	checkCtx, cancel := context.WithTimeout(
		lifetime,
		10*time.Second,
	)
	defer cancel()

	if err := db.PingContext(checkCtx); err != nil {
		return errConfiguration
	}

	// Verificar el usuario real de la conexion.
	// La autorizacion definitiva se comprueba tambien
	// dentro de cada transaccion del PostgresOperator.
	var sessionUser, currentUser string

	if err := db.QueryRowContext(
		checkCtx,
		"SELECT session_user::text, current_user::text",
	).Scan(&sessionUser, &currentUser); err != nil {
		return errConfiguration
	}

	if sessionUser != executorLogin ||
		currentUser != executorLogin {
		return errConfiguration
	}

	verifier, err := makeVerifier(
		lifetime,
		cfg.tenantID,
		cfg.executorClientID,
		cfg.publicClientID,
		cfg.publicClientID,
	)
	if err != nil {
		return errConfiguration
	}

	directory, err := adminexecutor.NewPostgresDirectory(db)
	if err != nil {
		return err
	}

	operator, err := adminexecutor.NewPostgresOperator(db)
	if err != nil {
		return err
	}

	service, err := adminexecutor.New(
		cfg.tenantID,
		verifier,
		directory,
		operator,
	)
	if err != nil {
		return err
	}

	handler, err := adminexecutor.NewPrivateAdminHTTPHandler(
		service,
	)
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              cfg.listenAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    16 << 10,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
		},
	}

	serveResult := make(chan error, 1)

	if listener == nil {
		listener, err = net.Listen("tcp", cfg.listenAddr)
		if err != nil {
			return errConfiguration
		}
	}

	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok || addr.IP == nil || !addr.IP.IsLoopback() {
		_ = listener.Close()
		return errConfiguration
	}
	defer listener.Close()

	go func() {
		serveResult <- server.ServeTLS(
			listener,
			cfg.tlsCertFile,
			cfg.tlsKeyFile,
		)
	}()

	select {
	case err := <-serveResult:
		if err == nil || errors.Is(
			err, http.ErrServerClosed,
		) {
			return nil
		}
		return errConfiguration

	case <-lifetime.Done():
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			return errConfiguration
		}

		err := <-serveResult
		if err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			return errConfiguration
		}

		return nil
	}
}
