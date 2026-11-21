package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const baselineVerifierSHA256 = "93c34df6a258c0a1346811ff9c309f60acba5cb9965b9203dab6fa9b6e5a13a3"

// extractPinnedBaselineDO acepta exclusivamente el SQL
// estructural previamente validado mediante SHA-256.
//
// Retira los limites transaccionales del archivo, para
// ejecutar su bloque DO en una transaccion read-only Go.
func extractPinnedBaselineDO(data []byte) (string, error) {
	actual := fmt.Sprintf("%x", sha256.Sum256(data))

	if actual != baselineVerifierSHA256 {
		return "", errors.New(
			"SEC006: checksum del verificador baseline incorrecto",
		)
	}

	content := string(data)

	if !strings.Contains(
		content, "BEGIN TRANSACTION READ ONLY;",
	) || !strings.Contains(content, "\nROLLBACK;") {
		return "", errors.New(
			"SEC006: limites de verificador invalidos",
		)
	}

	start := strings.Index(content, "DO $baseline$")
	end := strings.LastIndex(content, "$baseline$;")

	if start < 0 || end <= start {
		return "", errors.New(
			"SEC006: bloque DO baseline no encontrado",
		)
	}

	body := strings.TrimSpace(
		content[start : end+len("$baseline$;")],
	)

	if !strings.HasPrefix(body, "DO $baseline$") ||
		!strings.HasSuffix(body, "$baseline$;") {
		return "", errors.New(
			"SEC006: bloque baseline inesperado",
		)
	}

	return body, nil
}

// verifyBaselineStructural ejecuta una comprobacion
// de catalogo en una transaccion de solo lectura.
//
// true: estructura muestreada conforme.
// false: falta un objeto estructural conocido.
//
// Nunca certifica por si solo el historial 0001-0015.
func verifyBaselineStructural(
	ctx context.Context,
	conn *pgx.Conn,
	checker []byte,
) (bool, error) {
	if ctx == nil || conn == nil {
		return false, errors.New(
			"SEC006: verificacion sin conexion o contexto",
		)
	}

	body, err := extractPinnedBaselineDO(checker)
	if err != nil {
		return false, err
	}

	tx, err := conn.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return false, err
	}

	defer func() {
		rollbackCtx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()
		_ = tx.Rollback(rollbackCtx)
	}()

	valid, err := verifyBaselineStructuralTx(ctx, tx, body)
	if err != nil {
		return false, err
	}

	if !valid {
		return false, nil
	}

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}

	return true, nil
}

// verifyBaselineStructuralTx ejecuta el SQL en la
// transaccion recibida, ya validado por SHA-256.
func verifyBaselineStructuralTx(
	ctx context.Context,
	tx pgx.Tx,
	body string,
) (bool, error) {
	if ctx == nil || tx == nil ||
		!strings.HasPrefix(body, "DO $baseline$") ||
		!strings.HasSuffix(body, "$baseline$;") {
		return false, errors.New(
			"SEC006: verificador o transaccion invalidos",
		)
	}
	_, err := tx.Exec(
		ctx,
		body,
		pgx.QueryExecModeSimpleProtocol,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "P0001" &&
			strings.HasPrefix(
				pgErr.Message,
				"SEC006 BASELINE:",
			) {
			return false, nil
		}

		return false, fmt.Errorf(
			"SEC006: fallo inesperado del verificador: %w",
			err,
		)
	}

	return true, nil
}

// observeAdoptionWithBaseline combina la observacion
// real del catalogo con la verificacion estructural.
//
// Las consultas ocurren en transacciones read-only
// separadas. Por ello el resultado solo sirve para
// revision; NO permite autorizar apply.
func observeAdoptionWithBaseline(
	ctx context.Context,
	conn *pgx.Conn,
	repositoryRoot string,
) (adoptionFacts, error) {
	var facts adoptionFacts

	if strings.TrimSpace(repositoryRoot) == "" {
		return facts, errors.New(
			"SEC006: ruta del repositorio ausente",
		)
	}

	path := filepath.Join(
		repositoryRoot,
		"docs",
		"mvp4",
		"sec006-sql-draft",
		"PG16_verify_sec006_baseline_structural.sql",
	)

	checker, err := os.ReadFile(path)
	if err != nil {
		return facts, fmt.Errorf(
			"SEC006: leer verificador: %w", err,
		)
	}

	// Verificar SHA-256 antes de abrir una transaccion.
	body, err := extractPinnedBaselineDO(checker)
	if err != nil {
		return facts, err
	}

	if ctx == nil || conn == nil {
		return facts, errors.New(
			"SEC006: observacion sin conexion o contexto",
		)
	}

	tx, err := conn.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return facts, err
	}

	defer func() {
		rollbackCtx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()
		_ = tx.Rollback(rollbackCtx)
	}()

	facts, err = observeAdoptionFactsTx(ctx, tx)
	if err != nil {
		return facts, err
	}

	valid, err := verifyBaselineStructuralTx(ctx, tx, body)
	if err != nil {
		return facts, err
	}

	facts.BaselineVerified = valid

	// Si el DO rechazo el esquema con P0001,
	// dejamos que el rollback cierre la transaccion.
	if !valid {
		return facts, nil
	}

	if err := tx.Commit(ctx); err != nil {
		return facts, err
	}

	return facts, nil
}
