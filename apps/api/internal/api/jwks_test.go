package api

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"github.com/PINGESO-CIVIL/ms-gestor-documental/apps/api/internal/config"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCorrelacionJWKS(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Request-Id") != "operacion-1" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("cabeceras incorrectas")
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()
	ctx := context.WithValue(context.Background(), peticionContexto, "operacion-1")
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Authorization", "Bearer prueba")
	r.Header.Set("Cookie", "sesion=prueba")
	res, err := (transporteJWKS{base: http.DefaultTransport}).RoundTrip(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
}

func TestJWKSNoDisponible(t *testing.T) {
	for _, modo := range []string{"invalido", "rechazo", "lento"} {
		t.Run(modo, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch modo {
				case "invalido":
					_, _ = w.Write([]byte(`{"keys":"no es una lista"}`))
				case "rechazo":
					w.WriteHeader(http.StatusForbidden)
				case "lento":
					select {
					case <-r.Context().Done():
					case <-time.After(9 * time.Second):
					}
				}
			}))
			defer srv.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			inicio := time.Now()
			auth, err := Autenticacion(ctx, config.Config{JWKS: srv.URL, Emisor: "g6", Audiencia: "g7"})
			if err != nil {
				t.Fatal(err)
			}
			// Keyfunc permite arrancar sin claves. La decisión se comprueba en la ruta protegida.
			mux := http.NewServeMux()
			Nueva(mux, nil, "test", false, auth)
			_, privada, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				t.Fatal(err)
			}
			token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, jwt.MapClaims{
				"sub": "11111111-1111-4111-8111-111111111111", "iss": "g6", "aud": "g7",
				"exp": time.Now().Add(time.Minute).Unix(), "permisos": []string{"documentos:leer"},
			})
			token.Header["kid"] = "desconocida"
			firma, err := token.SignedString(privada)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodGet, "/api/v1/documentos", nil)
			req.Header.Set("Authorization", "Bearer "+firma)
			res := httptest.NewRecorder()
			if time.Since(inicio) > 7*time.Second {
				t.Fatal("inicio fuera de plazo")
			}
			inicio = time.Now()
			mux.ServeHTTP(res, req)
			if res.Code != http.StatusUnauthorized {
				t.Fatalf("sin clave válida: estado %d, esperado 401", res.Code)
			}
			if time.Since(inicio) > 7*time.Second {
				t.Fatal("se excedió el timeout del cliente JWKS")
			}
		})
	}
}
