package store

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"strings"

	"github.com/PINGESO-CIVIL/ms-gestor-documental/apps/api/internal/repository"
	"github.com/PINGESO-CIVIL/ms-gestor-documental/apps/api/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type claves struct {
	activa    string
	versiones map[string]cipher.AEAD
}

// Primera línea activa. Las siguientes permiten leer datos de versiones anteriores.
func leerClaves(ruta string) (*claves, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, errors.New("no se pudo leer el archivo de cifrado")
	}
	c := &claves{versiones: make(map[string]cipher.AEAD)}
	for _, linea := range strings.Fields(string(datos)) {
		raw, err := base64.StdEncoding.DecodeString(linea)
		if err != nil || len(raw) != 32 {
			return nil, errors.New("clave AES-256 inválida")
		}
		hash := sha256.Sum256(raw)
		id := hex.EncodeToString(hash[:16])
		bloque, err := aes.NewCipher(raw)
		if err != nil {
			return nil, err
		}
		aead, err := cipher.NewGCMWithRandomNonce(bloque)
		if err != nil {
			return nil, err
		}
		if c.activa == "" {
			c.activa = id
		}
		c.versiones[id] = aead
	}
	if c.activa == "" {
		return nil, errors.New("falta la clave de cifrado")
	}
	return c, nil
}

func Nuevo(pool *pgxpool.Pool, ruta string) (*Postgres, error) {
	c, err := leerClaves(ruta)
	if err != nil {
		return nil, err
	}
	return &Postgres{Pool: pool, claves: c}, nil
}

// El nonce de 12 bytes y la etiqueta de 16 bytes quedan en el mismo bytea.
// La firma vincula los metadatos, el propietario y el hash del original.
func asociados(d service.Documento) []byte {
	return []byte("documental:aes-gcm:v1\n" + d.ID + "\n" + d.Propietario + "\n" + d.Firma)
}
func (c *claves) cifrar(d service.Documento) []byte {
	return c.versiones[c.activa].Seal(nil, nil, d.Contenido, asociados(d))
}
func documento(f repository.Documento) service.Documento {
	return service.Documento{ID: texto(f.ID), Propietario: texto(f.Propietario), Nombre: f.Nombre, Tipo: f.Tipo, Tamano: f.Tamano, Hash: f.Hash, Firma: f.Firma, ClaveID: f.ClaveID, CreadoEn: f.CreadoEn.Time.UTC()}
}
func (c *claves) descifrar(f repository.Documento) (service.Documento, error) {
	d := documento(f)
	aead, ok := c.versiones[f.CifradoID]
	if !ok {
		return d, errors.New("versión de cifrado no disponible")
	}
	datos, err := aead.Open(nil, nil, f.Contenido, asociados(d))
	if err != nil {
		return d, service.ErrIntegridad
	}
	d.Contenido = datos
	return d, nil
}

// Cada fila heredada se confirma por separado. Un reinicio retoma las pendientes.
func (p *Postgres) Preparar(ctx context.Context, s *service.Servicio) error {
	firmaID, _ := s.ClavePublica()
	usadas, err := repository.New(p.Pool).ClavesEnUso(ctx)
	if err != nil {
		return err
	}
	for _, u := range usadas {
		if p.claves.versiones[u.CifradoID] == nil || u.ClaveID != firmaID {
			return errors.New("faltan claves para documentos existentes")
		}
	}
	for {
		err = pgx.BeginFunc(ctx, p.Pool, func(tx pgx.Tx) error {
			q := repository.New(tx)
			f, err := q.PendienteCifrado(ctx)
			if err != nil {
				return err
			}
			d := documento(f)
			d.Contenido = f.Contenido
			if !s.Verificar(d) {
				return errors.New("documento anterior con firma o hash inválido")
			}
			return q.CifrarExistente(ctx, repository.CifrarExistenteParams{ID: f.ID, CifradoID: p.claves.activa, Contenido: p.claves.cifrar(d)})
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}
