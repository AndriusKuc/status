package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AndriusKuc/status/internal/menu"
)

func TestRunExport(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "dist")

	var stderr bytes.Buffer
	args := []string{"export", "-out", dir, "-base-url", "https://kafana.example"}
	if err := run(context.Background(), args, &bytes.Buffer{}, &stderr); err != nil {
		t.Fatalf("run: %v\n%s", err, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "404.html")); err != nil {
		t.Error(err)
	}
}

func TestRunRejectsUnknownCommand(t *testing.T) {
	var stderr bytes.Buffer
	if err := run(context.Background(), []string{"cook"}, &bytes.Buffer{}, &stderr); err == nil {
		t.Error("run accepted an unknown command")
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Error("usage was not printed")
	}
}

func TestWriteCredits(t *testing.T) {
	items := []menu.Item{
		{Code: 200, Dish: menu.Dish{Name: "Burek"}, Photo: menu.Photo{
			Author: "A. Baker", License: "CC BY-SA 4.0",
			LicenseURL: "https://creativecommons.org/licenses/by-sa/4.0", Source: "https://example.org/burek",
		}},
		{Code: 404, Dish: menu.Dish{Name: "Prazan tanjir"}, Photo: menu.Photo{
			Author: "N. Body", License: "Public domain", Source: "https://example.org/plate",
		}},
	}

	var out bytes.Buffer
	if err := writeCredits(&out, items); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"| 200 | Burek | A. Baker | [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0) | [Commons](https://example.org/burek) |",
		"| 404 | Prazan tanjir | N. Body | Public domain | [Commons](https://example.org/plate) |",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("credits are missing the row:\n%s\ngot:\n%s", want, out.String())
		}
	}
}
