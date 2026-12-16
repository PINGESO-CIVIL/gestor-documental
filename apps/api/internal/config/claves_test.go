package config

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRechazarFirmaInvalida(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "inexistente")
	if _, err := LeerClave(ruta); err == nil {
		t.Fatal("se aceptó un archivo ausente")
	}
	for _, valor := range []string{"invalido!", base64.StdEncoding.EncodeToString(make([]byte, 32)), base64.StdEncoding.EncodeToString(make([]byte, 64))} {
		if err := os.WriteFile(ruta, []byte(valor), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LeerClave(ruta); err == nil || strings.Contains(err.Error(), valor) {
			t.Fatal("falló el tratamiento de una clave inválida")
		}
	}
}
