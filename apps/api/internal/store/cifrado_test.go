package store

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestRechazarArchivoDeCifradoInvalido(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "claves")
	if _, err := leerClaves(ruta); err == nil {
		t.Fatal("se aceptó un archivo ausente")
	}
	for _, valor := range []string{"", "invalido!", base64.StdEncoding.EncodeToString(make([]byte, 16)), base64.StdEncoding.EncodeToString(make([]byte, 64))} {
		if err := os.WriteFile(ruta, []byte(valor), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := leerClaves(ruta); err == nil {
			t.Fatal("se aceptó una clave inválida")
		}
	}
}
