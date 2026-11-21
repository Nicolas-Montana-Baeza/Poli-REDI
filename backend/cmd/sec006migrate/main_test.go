package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func repositoryRoot() string {
	return filepath.Join("..", "..", "..")
}

func TestLoadPlan(t *testing.T) {
	items, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	if len(items) != 10 {
		t.Fatalf("migraciones: %d", len(items))
	}

	if items[0].Number != 16 ||
		items[9].Number != 25 {
		t.Fatalf("orden incorrecto: %+v", items)
	}
}

func TestRejectApply(t *testing.T) {
	if err := run([]string{"apply"}); err == nil {
		t.Fatal("apply no debe estar habilitado")
	}
}

func TestSQLBoundaries(t *testing.T) {
	cases := []struct {
		name string
		sql  string
		ok   bool
	}{
		{
			"correcto",
			"BEGIN;\nSELECT 1;\nCOMMIT;\n",
			true,
		},
		{
			"sin_commit",
			"BEGIN;\nSELECT 1;\n",
			false,
		},
		{
			"duplicado",
			"BEGIN;\nBEGIN;\nCOMMIT;\n",
			false,
		},
		{
			"metacomando",
			"BEGIN;\n\\gset\nCOMMIT;\n",
			false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateSQL([]byte(tc.sql))
			if (err == nil) != tc.ok {
				t.Fatalf("resultado inesperado: %v", err)
			}
		})
	}
}

func TestRejectModifiedMigration(t *testing.T) {
	root := repositoryRoot()
	items, err := loadPlan(root)
	if err != nil {
		t.Fatal(err)
	}

	tmp := t.TempDir()

	manifestRelative := filepath.Join(
		"docs", "mvp4", "sec006-sql-draft",
		"SEC006_DEPLOYMENT_PLAN.md",
	)

	manifest, err := os.ReadFile(
		filepath.Join(root, manifestRelative),
	)
	if err != nil {
		t.Fatal(err)
	}

	destManifest := filepath.Join(tmp, manifestRelative)
	if err := os.MkdirAll(
		filepath.Dir(destManifest), 0755,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		destManifest, manifest, 0644,
	); err != nil {
		t.Fatal(err)
	}

	for _, item := range items {
		relative := filepath.Join(
			"database", "postgres",
			"migrations", item.Filename,
		)

		data, err := os.ReadFile(
			filepath.Join(root, relative),
		)
		if err != nil {
			t.Fatal(err)
		}

		if item.Number == 25 {
			data = append(
				data, []byte("\n-- cambio no autorizado\n")...,
			)
		}

		destination := filepath.Join(tmp, relative)

		if err := os.MkdirAll(
			filepath.Dir(destination), 0755,
		); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(
			destination, data, 0644,
		); err != nil {
			t.Fatal(err)
		}
	}

	_, err = loadPlan(tmp)
	if err == nil ||
		!strings.Contains(err.Error(), "checksum") {
		t.Fatalf(
			"modificacion no detectada: %v", err,
		)
	}
}
