package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	firstMigration = 16
	lastMigration  = 25
)

type migration struct {
	Number   int
	Filename string
	SHA256   string
	Bytes    int
}

func loadPlan(root string) ([]migration, error) {
	manifestPath := filepath.Join(
		root,
		"docs",
		"mvp4",
		"sec006-sql-draft",
		"SEC006_DEPLOYMENT_PLAN.md",
	)

	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("leer manifiesto: %w", err)
	}

	items := make([]migration, 0, 10)

	for _, line := range strings.Split(string(manifest), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "|") {
			continue
		}

		columns := strings.Split(line, "|")
		if len(columns) < 5 {
			continue
		}

		numberText := strings.TrimSpace(columns[1])
		if len(numberText) != 4 {
			continue
		}

		number, err := strconv.Atoi(numberText)
		if err != nil {
			continue
		}

		expectedNumber := firstMigration + len(items)
		if number != expectedNumber || number > lastMigration {
			return nil, fmt.Errorf(
				"orden inesperado: %04d; esperado %04d",
				number,
				expectedNumber,
			)
		}

		name := strings.Trim(
			strings.TrimSpace(columns[2]), "`",
		)
		hash := strings.Trim(
			strings.TrimSpace(columns[3]), "`",
		)

		prefix := fmt.Sprintf("PG16_%04d_", number)

		if filepath.Base(name) != name ||
			!strings.HasPrefix(name, prefix) ||
			!strings.HasSuffix(name, ".sql") {
			return nil, fmt.Errorf(
				"nombre inseguro o inesperado: %q",
				name,
			)
		}

		if len(hash) != 64 {
			return nil, fmt.Errorf(
				"SHA-256 invalido: %s", name,
			)
		}
		if _, err := hex.DecodeString(hash); err != nil {
			return nil, fmt.Errorf(
				"checksum invalido: %s: %w", name, err,
			)
		}

		path := filepath.Join(
			root,
			"database",
			"postgres",
			"migrations",
			name,
		)

		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf(
				"leer %s: %w", name, err,
			)
		}

		computed := fmt.Sprintf(
			"%x", sha256.Sum256(data),
		)

		if !strings.EqualFold(computed, hash) {
			return nil, fmt.Errorf(
				"checksum no coincide: %s", name,
			)
		}

		if err := validateSQL(data); err != nil {
			return nil, fmt.Errorf(
				"%s: %w", name, err,
			)
		}

		items = append(items, migration{
			Number:   number,
			Filename: name,
			SHA256:   computed,
			Bytes:    len(data),
		})
	}

	expectedCount := lastMigration - firstMigration + 1

	if len(items) != expectedCount {
		return nil, fmt.Errorf(
			"se esperaban %d migraciones; encontradas %d",
			expectedCount,
			len(items),
		)
	}

	return items, nil
}

func validateSQL(data []byte) error {
	var statements []string
	begins := 0
	commits := 0

	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)

		if trimmed == "" ||
			strings.HasPrefix(trimmed, "--") {
			continue
		}

		if strings.HasPrefix(trimmed, `\`) {
			return errors.New(
				"metacomando psql no permitido",
			)
		}

		statements = append(statements, trimmed)

		if strings.EqualFold(trimmed, "BEGIN;") {
			begins++
		}

		if strings.EqualFold(trimmed, "COMMIT;") {
			commits++
		}
	}

	if len(statements) < 2 ||
		!strings.EqualFold(statements[0], "BEGIN;") ||
		!strings.EqualFold(
			statements[len(statements)-1], "COMMIT;",
		) ||
		begins != 1 ||
		commits != 1 {
		return errors.New(
			"limites transaccionales inesperados",
		)
	}

	return nil
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New(
			"uso: sec006migrate plan --repo-root RUTA",
		)
	}

	if args[0] != "plan" {
		return errors.New(
			"modo no habilitado: apply permanece bloqueado",
		)
	}

	flags := flag.NewFlagSet(
		"plan", flag.ContinueOnError,
	)
	root := flags.String(
		"repo-root",
		"..",
		"raiz del repositorio Poli-REDI",
	)

	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("argumentos adicionales no permitidos")
	}

	items, err := loadPlan(*root)
	if err != nil {
		return err
	}

	fmt.Println(
		"=== SEC-006: PLAN OFFLINE VALIDADO ===",
	)

	for _, item := range items {
		fmt.Printf(
			"%04d | %s | %s | %d bytes\n",
			item.Number,
			item.Filename,
			item.SHA256,
			item.Bytes,
		)
	}

	fmt.Printf(
		"PASS: %d migraciones verificadas\n",
		len(items),
	)
	fmt.Println("SIN CONEXION A POSTGRESQL")
	fmt.Println("SIN APLICACION DE MIGRACIONES")

	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}
