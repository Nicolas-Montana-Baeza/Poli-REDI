package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPinnedBaselineVerifier(t *testing.T) {
	path := filepath.Join(
		repositoryRoot(),
		"docs",
		"mvp4",
		"sec006-sql-draft",
		"PG16_verify_sec006_baseline_structural.sql",
	)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	body, err := extractPinnedBaselineDO(data)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(body, "DO $baseline$") {
		t.Fatal("no se extrajo el bloque DO")
	}

	if !strings.HasSuffix(body, "$baseline$;") {
		t.Fatal("bloque DO truncado")
	}

	if strings.HasPrefix(
		body, "BEGIN TRANSACTION READ ONLY;",
	) {
		t.Fatal("BEGIN exterior no retirado")
	}

	modified := append(
		append([]byte(nil), data...),
		[]byte("\n-- alteracion\n")...,
	)

	if _, err := extractPinnedBaselineDO(
		modified,
	); err == nil {
		t.Fatal("verificador alterado aceptado")
	}
}

func TestBaselineVerificationFailsClosed(t *testing.T) {
	if _, err := verifyBaselineStructural(
		nil, nil, nil,
	); err == nil {
		t.Fatal("conexion y contexto ausentes aceptados")
	}

	if _, err := observeAdoptionWithBaseline(
		nil, nil, "",
	); err == nil {
		t.Fatal("ruta ausente aceptada")
	}
}

func TestBaselineDoesNotAuthorizeApply(t *testing.T) {
	if err := run([]string{"apply"}); err == nil {
		t.Fatal("apply fue habilitado")
	}
}
