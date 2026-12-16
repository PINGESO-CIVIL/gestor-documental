package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	ruta := os.Getenv("SIGNING_KEY_FILE")
	if ruta == "" {
		ruta = ".secrets/firma.key"
	}
	cifrado := os.Getenv("ENCRYPTION_KEYS_FILE")
	if cifrado == "" {
		cifrado = filepath.Join(filepath.Dir(ruta), "cifrado.keys")
	}
	if filepath.Clean(ruta) == filepath.Clean(cifrado) {
		panic("se requieren archivos de claves distintos")
	}
	_, privada, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	crear(ruta, privada)
	clave := make([]byte, 32)
	if _, err := rand.Read(clave); err != nil {
		panic(err)
	}
	crear(cifrado, clave)
}

func crear(ruta string, datos []byte) {
	if _, err := os.Stat(ruta); err == nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0700); err != nil {
		panic(err)
	}
	f, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		panic(err)
	}
	if _, err = f.WriteString(base64.StdEncoding.EncodeToString(datos)); err != nil {
		panic(err)
	}
	if err = f.Close(); err != nil {
		panic(err)
	}
	fmt.Println("Clave creada; conservarla junto con los respaldos")
}
