package e2e

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
)

// Reproduce el formato de firma v1 independientemente del código bajo prueba.
func sembrarLegado(t *testing.T, db *pgx.Conn, clave ed25519.PrivateKey, actor string) string {
	t.Helper()
	ctx := context.Background()
	id := "77777777-7777-4777-8777-777777777777"
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte("previo")))
	publica := sha256.Sum256(clave.Public().(ed25519.PublicKey))
	mensaje := fmt.Sprintf("documental:v1\n%s\n%s\nantes.txt\ntext/plain\n6\n%s", id, actor, hash)
	firma := base64.StdEncoding.EncodeToString(ed25519.Sign(clave, []byte(mensaje)))
	_, err := db.Exec(ctx, `INSERT INTO documentos(id,propietario,nombre,tipo,tamano,contenido,hash,firma,clave_id)
 VALUES($1,$2,'antes.txt','text/plain',6,'previo',$3,$4,$5)`, id, actor, hash, firma, fmt.Sprintf("%x", publica[:8]))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, "INSERT INTO auditoria(documento_id,actor,accion,request_id) VALUES($1,$2,'documento.creado','antigua')", id, actor); err != nil {
		t.Fatal(err)
	}
	return id
}
