package e2e

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"io"
	"math"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestFlujoDocumental(t *testing.T) {
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		t.Skip("requiere TEST_DATABASE_URL; no sustituye PostgreSQL con mocks")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx)
	nombre := fmt.Sprintf("documental_test_%d", time.Now().UnixNano())
	if _, err = admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{nombre}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = admin.Exec(ctx, "DROP DATABASE "+pgx.Identifier{nombre}.Sanitize()+" WITH (FORCE)") }()
	dsn, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	dsn.Path = "/" + nombre
	cfg, err := pgx.ParseConfig(dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	db, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(ctx)
	migrar := func(version int64) {
		t.Helper()
		conexion, err := sql.Open("pgx", cfg.ConnString())
		if err != nil {
			t.Fatal(err)
		}
		defer conexion.Close()
		if err := goose.SetDialect("postgres"); err != nil {
			t.Fatal(err)
		}
		if err := goose.UpTo(conexion, "../db/migrations", version); err != nil {
			t.Fatal(err)
		}
	}
	migrar(1)
	publica, privada, _ := ed25519.GenerateKey(rand.Reader)
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]any{"kty": "OKP", "crv": "Ed25519", "alg": "EdDSA", "kid": "prueba", "x": base64.RawURLEncoding.EncodeToString(publica)}}})
	}))
	defer jwks.Close()
	tokenEspecial := func(sub string, permisos []string, exp time.Time, alg, emisor, audiencia string, firma ed25519.PrivateKey) string {
		var metodo jwt.SigningMethod = jwt.SigningMethodEdDSA
		var clave any = firma
		if alg == "HS256" {
			metodo = jwt.SigningMethodHS256
			clave = []byte("clave-sintetica-solo-pruebas")
		}
		j := jwt.NewWithClaims(metodo, jwt.MapClaims{"sub": sub, "iss": emisor, "aud": audiencia, "exp": exp.Unix(), "permisos": permisos})
		j.Header["kid"] = "prueba"
		s, e := j.SignedString(clave)
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	token := func(sub string, permisos []string, exp time.Time, alg string) string {
		return tokenEspecial(sub, permisos, exp, alg, "e2e", "documental", privada)
	}
	_, firmaDoc, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	propietario := "22222222-2222-4222-8222-222222222222"
	legado := sembrarLegado(t, db, firmaDoc, propietario)
	migrar(math.MaxInt64)
	operador := token(propietario, []string{"documentos:leer", "documentos:operar"}, time.Now().Add(time.Hour), "")
	lector := token(propietario, []string{"documentos:leer"}, time.Now().Add(time.Hour), "")
	ajeno := token("33333333-3333-4333-8333-333333333333", []string{"documentos:leer", "documentos:operar"}, time.Now().Add(time.Hour), "")
	dir := t.TempDir()
	claveRuta := filepath.Join(dir, "firma.key")
	if err = os.WriteFile(claveRuta, []byte(base64.StdEncoding.EncodeToString(firmaDoc)), 0600); err != nil {
		t.Fatal(err)
	}
	rutaAES := filepath.Join(dir, "cifrado.keys")
	nuevaClave := func() string {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			t.Fatal(err)
		}
		return base64.StdEncoding.EncodeToString(b)
	}
	claveInicial := nuevaClave()
	guardarClaves := func(claves ...string) {
		if err := os.WriteFile(rutaAES, []byte(strings.Join(claves, "\n")), 0600); err != nil {
			t.Fatal(err)
		}
	}
	guardarClaves(claveInicial)
	bin := os.Getenv("API_BINARY")
	if bin == "" {
		t.Fatal("API_BINARY requerido: ejecutar pnpm test:e2e:api")
	}
	logFile, err := os.Create(filepath.Join(dir, "api.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer logFile.Close()
	var entrada io.WriteCloser
	ctxInicio, cancelar := context.WithTimeout(ctx, 2*time.Minute)
	defer cancelar()
	iniciar := func() *exec.Cmd {
		cmd := exec.CommandContext(ctxInicio, bin)
		cmd.Env = append(os.Environ(), "API_PORT=8080", "API_ENV=test", "API_TEST_CONTROL=stdin", "API_MOCKS=false", "DATABASE_URL="+cfg.ConnString(), "AUTH_JWKS_URL="+jwks.URL, "AUTH_ISSUER=e2e", "AUTH_AUDIENCE=documental", "AUTH_COOKIE_NAME=sesion", "FRONTEND_URL=http://localhost:5170", "ENCRYPTION_KEYS_FILE="+rutaAES, "SIGNING_KEY_FILE="+claveRuta, "TZ="+os.Getenv("TZ"))
		cmd.Stdout = logFile
		cmd.Stderr = logFile
		entrada, err = cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		return cmd
	}
	detener := func(cmd *exec.Cmd) {
		_ = entrada.Close()
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
		if b, e := os.ReadFile(logFile.Name()); e == nil {
			_ = os.MkdirAll("../../../.artifacts", 0700)
			_ = os.WriteFile("../../../.artifacts/e2e-api.log", b, 0600)
		}
	}
	cmd := iniciar()
	defer func() {
		if cmd != nil {
			detener(cmd)
		}
	}()
	client := &http.Client{Timeout: 15 * time.Second}
	var secuencia atomic.Uint64
	request := func(metodo, ruta, token string, cuerpo io.Reader, tipo string, opciones ...http.Header) (int, []byte, http.Header) {
		req, e := http.NewRequest(metodo, "http://127.0.0.1:8080"+ruta, cuerpo)
		if e != nil {
			t.Fatal(e)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if tipo != "" {
			req.Header.Set("Content-Type", tipo)
		}
		req.Header.Set("X-Request-Id", fmt.Sprintf("e2e-%d", secuencia.Add(1)))
		for _, headers := range opciones {
			for k, v := range headers {
				req.Header[k] = v
			}
		}
		r, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer r.Body.Close()
		b, e := io.ReadAll(r.Body)
		if e != nil {
			t.Fatal(e)
		}
		rid := r.Header.Get("X-Request-Id")
		if rid == "" || (req.Header.Get("X-Request-Id") != "" && rid != req.Header.Get("X-Request-Id")) {
			t.Error("correlación HTTP inválida")
		}
		if r.StatusCode >= 400 && strings.HasPrefix(ruta, "/api/") {
			var problema struct {
				Status int
				Title  string
			}
			medio, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if medio != "application/problem+json" || json.Unmarshal(b, &problema) != nil || problema.Status != r.StatusCode || problema.Title == "" {
				t.Errorf("problema RFC 9457 inválido para %s: %d %s", ruta, r.StatusCode, medio)
			}
			for _, secreto := range []string{"SQLSTATE", "fallo de prueba", "goroutine ", ".go:", "postgres://", dir} {
				if bytes.Contains(b, []byte(secreto)) {
					t.Error("error con detalle interno")
				}
			}
		}
		return r.StatusCode, b, r.Header
	}
	esperar := func() {
		t.Helper()
		for i := 0; i < 100; i++ {
			r, e := client.Get("http://127.0.0.1:8080/readyz")
			if e == nil {
				r.Body.Close()
				if r.StatusCode == 200 {
					return
				}
			}
			time.Sleep(100 * time.Millisecond)
		}
		b, _ := os.ReadFile(logFile.Name())
		t.Fatalf("API no inició: %s", b)
	}
	esperar()
	var reporte strings.Builder
	exigir := func(nombre string, actual, esperado int) {
		t.Helper()
		if actual != esperado {
			t.Fatalf("%s: estado %d, esperado %d", nombre, actual, esperado)
		}
		fmt.Fprintf(&reporte, "- %s: %d\n", nombre, actual)
	}
	subir := func(nombre string, b []byte, token string, headers http.Header) (int, []byte, http.Header) {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		p, e := w.CreateFormFile("archivo", nombre)
		if e != nil {
			t.Fatal(e)
		}
		_, _ = p.Write(b)
		_ = w.Close()
		return request("POST", "/api/v1/documentos", token, &buf, w.FormDataContentType(), headers)
	}
	cargar := func(nombre string, b []byte, token string) (int, []byte) {
		status, res, _ := subir(nombre, b, token, nil)
		return status, res
	}
	status, _, _ := request("GET", "/api/v1/documentos", "", nil, "")
	exigir("sin sesión", status, 401)
	for _, ruta := range []string{"/healthz", "/readyz"} {
		code, _, _ := request("GET", ruta, "", nil, "")
		if code != 200 {
			t.Fatal(ruta, code)
		}
	}
	for _, caso := range []struct {
		emisor, audiencia, sub string
		clave                  ed25519.PrivateKey
	}{
		{"otro", "documental", propietario, privada}, {"e2e", "otro", propietario, privada}, {"e2e", "documental", "sin-uuid", privada}, {"e2e", "documental", propietario, firmaDoc},
	} {
		jwtPrueba := tokenEspecial(caso.sub, []string{"documentos:leer"}, time.Now().Add(time.Hour), "", caso.emisor, caso.audiencia, caso.clave)
		st, _, _ := request("GET", "/api/v1/documentos", jwtPrueba, nil, "")
		if st != 401 {
			t.Fatal("JWT inválido aceptado", st)
		}
	}
	status, _, _ = request("GET", "/api/v1/documentos", token(propietario, []string{"documentos:leer"}, time.Now().Add(-time.Hour), ""), nil, "")
	exigir("token vencido", status, 401)
	status, _, _ = request("GET", "/api/v1/documentos", token(propietario, []string{"documentos:leer"}, time.Now().Add(time.Hour), "HS256"), nil, "")
	exigir("algoritmo ajeno", status, 401)
	status, _, _ = request("GET", "/api/v1/documentos", token(propietario, nil, time.Now().Add(time.Hour), ""), nil, "")
	exigir("sin permiso", status, 403)
	status, _ = cargar("lector.txt", []byte("texto"), lector)
	exigir("lector no carga", status, 403)
	status, _ = cargar("vacio.txt", nil, operador)
	exigir("archivo vacío", status, 422)
	status, _ = cargar("..", []byte("texto"), operador)
	exigir("nombre inseguro", status, 422)
	status, _ = cargar("grande.txt", bytes.Repeat([]byte("a"), 20*1024*1024+1), operador)
	exigir("archivo grande", status, 413)
	contenido := []byte("contenido original para firma\n")
	status, b, cabecera := subir("informe.txt", contenido, operador, http.Header{"X-Request-Id": {""}})
	if status != 201 {
		t.Logf("respuesta carga: %s", b)
		rows, e := db.Query(ctx, "SELECT name,setting FROM pg_settings WHERE name='transaction_read_only'")
		if e == nil {
			for rows.Next() {
				var n, v string
				_ = rows.Scan(&n, &v)
				t.Log(n, v)
			}
			rows.Close()
		}
	}
	exigir("carga original", status, 201)
	var doc struct {
		ID   string `json:"id"`
		Hash string `json:"sha256"`
	}
	if err = json.Unmarshal(b, &doc); err != nil || doc.ID == "" {
		t.Fatalf("respuesta carga: %s", b)
	}
	validarAuditoria := func(id, actor, rid string) {
		t.Helper()
		var total, correctas int
		err := db.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE actor=$2 AND accion='documento.creado' AND request_id=$3 AND creado_en<=now()) FROM auditoria WHERE documento_id=$1`, id, actor, rid).Scan(&total, &correctas)
		if err != nil || total != 1 || correctas != 1 {
			t.Fatalf("auditoría inconsistente %d/%d: %v", correctas, total, err)
		}
	}
	validarAuditoria(doc.ID, propietario, cabecera.Get("X-Request-Id"))
	validarAuditoria(legado, propietario, "antigua")
	verificarLegado := func() {
		code, datos, _ := request("GET", "/api/v1/documentos/"+legado+"/contenido", lector, nil, "")
		if code != 200 || string(datos) != "previo" {
			t.Fatal("no se recuperó el documento del Hito 2", code)
		}
	}
	verificarLegado()
	var pendientes int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM documentos WHERE cifrado_id=''").Scan(&pendientes); err != nil || pendientes != 0 {
		t.Fatal("conversión incompleta", err)
	}
	for _, sufijo := range []string{"", "/contenido", "/verificacion"} {
		status, _, _ = request("GET", "/api/v1/documentos/"+doc.ID+sufijo, ajeno, nil, "")
		exigir("ajeno"+sufijo, status, 404)
	}
	if st, _, _ := request("GET", "/api/v1/documentos/55555555-5555-4555-8555-555555555555", lector, nil, ""); st != 404 {
		t.Fatal("inexistente", st)
	}
	st, otro, cab := subir("otro.txt", []byte("otro propietario"), ajeno, nil)
	var docB struct{ ID string }
	if st != 201 || json.Unmarshal(otro, &docB) != nil {
		t.Fatal("alta del segundo propietario", st)
	}
	validarAuditoria(docB.ID, "33333333-3333-4333-8333-333333333333", cab.Get("X-Request-Id"))
	comprobarLista := func(jwt, id, ajenoID string) {
		t.Helper()
		code, datos, _ := request("GET", "/api/v1/documentos?limite=100", jwt, nil, "")
		if code != 200 || !bytes.Contains(datos, []byte(id)) || bytes.Contains(datos, []byte(ajenoID)) {
			t.Fatal("listado no aislado")
		}
	}
	comprobarLista(lector, doc.ID, docB.ID)
	comprobarLista(ajeno, docB.ID, doc.ID)
	status, b, h := request("GET", "/api/v1/documentos/"+doc.ID+"/contenido", lector, nil, "")
	exigir("descarga lector", status, 200)
	if !bytes.Equal(b, contenido) || !strings.Contains(h.Get("Content-Disposition"), "attachment") {
		t.Fatal("descarga distinta al original")
	}
	status, b, _ = request("GET", "/api/v1/documentos/"+doc.ID+"/verificacion", lector, nil, "")
	exigir("verificación original", status, 200)
	if !bytes.Contains(b, []byte(`"valida":true`)) {
		t.Fatalf("firma inválida: %s", b)
	}
	var cifrado []byte
	var versionInicial string
	if err = db.QueryRow(ctx, "SELECT contenido,cifrado_id FROM documentos WHERE id=$1", doc.ID).Scan(&cifrado, &versionInicial); err != nil {
		t.Fatal(err)
	}
	if versionInicial == "" || len(cifrado) != len(contenido)+28 || bytes.Contains(cifrado, contenido) {
		t.Fatal("contenido sin cifrar")
	}
	reemplazar := func(data []byte) {
		if _, err = db.Exec(ctx, "UPDATE documentos SET contenido=$1 WHERE id=$2", data, doc.ID); err != nil {
			t.Fatal(err)
		}
	}
	cifrado[len(cifrado)-1] ^= 1
	reemplazar(cifrado)
	_, b, _ = request("GET", "/api/v1/documentos/"+doc.ID+"/verificacion", lector, nil, "")
	if !bytes.Contains(b, []byte(`"valida":false`)) {
		t.Fatal("no detectó manipulación")
	}
	if st, _, _ := request("GET", "/api/v1/documentos/"+doc.ID+"/contenido", lector, nil, ""); st != 503 {
		t.Fatal("descarga de contenido corrupto")
	}
	reporte.WriteString("- contenido alterado: detectado\n")
	cifrado[len(cifrado)-1] ^= 1
	reemplazar(cifrado)
	conteos := func() [2]int {
		t.Helper()
		var n [2]int
		if err := db.QueryRow(ctx, "SELECT (SELECT count(*) FROM documentos),(SELECT count(*) FROM auditoria)").Scan(&n[0], &n[1]); err != nil {
			t.Fatal(err)
		}
		return n
	}
	antes := conteos()
	type alta struct {
		ID  string
		rid string
	}
	var resultados [6]alta
	var wg sync.WaitGroup
	for i := range resultados {
		wg.Go(func() {
			code, data, head := subir("concurrente.txt", []byte("concurrencia"), operador, nil)
			if code != 201 || json.Unmarshal(data, &resultados[i]) != nil {
				t.Errorf("alta concurrente %d", code)
				return
			}
			resultados[i].rid = head.Get("X-Request-Id")
		})
	}
	wg.Wait()
	for _, a := range resultados {
		validarAuditoria(a.ID, propietario, a.rid)
	}
	despues := conteos()
	if despues != [2]int{antes[0] + 6, antes[1] + 6} {
		t.Fatal("conteos concurrentes inválidos")
	}
	reporte.WriteString("- 6 cargas concurrentes: documentos y auditorías consistentes\n")
	_, err = db.Exec(ctx, `CREATE FUNCTION rechazar_auditoria() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fallo de prueba'; END $$; CREATE TRIGGER fallo BEFORE INSERT ON auditoria FOR EACH ROW EXECUTE FUNCTION rechazar_auditoria();`)
	if err != nil {
		t.Fatal(err)
	}
	status, _ = cargar("rollback.txt", []byte("rollback"), operador)
	exigir("fallo auditoría", status, 503)
	if conteos() != despues {
		t.Fatal("quedó documento parcial")
	}
	reporte.WriteString("- fallo auditoría: rollback completo\n")
	if _, err = db.Exec(ctx, "DROP TRIGGER fallo ON auditoria; DROP FUNCTION rechazar_auditoria()"); err != nil {
		t.Fatal(err)
	}
	if st, _ := cargar(strings.Repeat("n", 201), []byte("x"), operador); st != 422 {
		t.Fatal("nombre largo", st)
	}
	if st, _ := cargar(strings.Repeat("n", 200), bytes.Repeat([]byte("a"), 20*1024*1024), operador); st != 201 {
		t.Fatal("máximos permitidos", st)
	}
	if st, _ := cargar("tipo.txt", []byte{0, 1, 2, 3}, operador); st != 422 {
		t.Fatal("tipo inválido", st)
	}
	// Solicitudes simultáneas con la misma clave deben converger incluso entre transacciones.
	idem := http.Header{"Idempotency-Key": {"e2e-reintento"}}
	baseIdem := conteos()
	for i := range resultados {
		wg.Go(func() {
			code, data, _ := subir("reintento.txt", contenido, operador, idem)
			if code != 201 || json.Unmarshal(data, &resultados[i]) != nil {
				t.Errorf("reintento %d", code)
			}
		})
	}
	wg.Wait()
	for _, a := range resultados {
		if a.ID == "" || a.ID != resultados[0].ID {
			t.Fatal("IDs repetidos inconsistentes")
		}
	}
	if st, _, _ := subir("reintento.txt", []byte("otro"), operador, idem); st != 409 {
		t.Fatal("conflicto", st)
	}
	if conteos() != [2]int{baseIdem[0] + 1, baseIdem[1] + 1} {
		t.Fatal("duplicación por reintento")
	}
	if st, _, _ := subir("reintento.txt", contenido, ajeno, idem); st != 201 {
		t.Fatal("clave no aislada por propietario")
	}
	if conteos() != [2]int{baseIdem[0] + 2, baseIdem[1] + 2} {
		t.Fatal("idempotencia mezcló propietarios")
	}
	antesReinicio := conteos()
	// Cookie mutante exige Origin correcto.
	req, _ := http.NewRequest("POST", "http://127.0.0.1:8080/api/v1/documentos", nil)
	req.AddCookie(&http.Cookie{Name: "sesion", Value: operador})
	req.Header.Set("Origin", "https://ajeno.invalid")
	r, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	exigir("origen ajeno", r.StatusCode, 403)
	detener(cmd)
	cmd = nil
	rotada := nuevaClave()
	guardarClaves(rotada, claveInicial)
	migrar(math.MaxInt64)
	cmd = iniciar()
	esperar()
	_, b, _ = request("GET", "/api/v1/documentos/"+doc.ID+"/verificacion", lector, nil, "")
	if !bytes.Contains(b, []byte(`"valida":true`)) {
		t.Fatal("firma no sobrevive reinicio")
	}
	comprobarLista(lector, doc.ID, docB.ID)
	if st, _, _ := request("GET", "/api/v1/documentos/"+doc.ID, lector, nil, ""); st != 200 {
		t.Fatal("metadatos tras reinicio")
	}
	if st, data, _ := request("GET", "/api/v1/documentos/"+doc.ID+"/contenido", lector, nil, ""); st != 200 || !bytes.Equal(data, contenido) {
		t.Fatal("descarga tras reinicio")
	}
	if conteos() != antesReinicio {
		t.Fatal("lecturas modificaron datos")
	}
	reporte.WriteString("- reinicio: firma y documento conservados\n")
	if st, _, _ := subir("reintento.txt", contenido, operador, idem); st != 201 || antesReinicio != conteos() {
		t.Fatal("reintento tras reinicio")
	}
	st, data, _ := subir("rotacion.txt", contenido, operador, nil)
	var nuevo struct{ ID string }
	if st != 201 || json.Unmarshal(data, &nuevo) != nil {
		t.Fatal("alta tras rotación")
	}
	var versionNueva string
	if err = db.QueryRow(ctx, "SELECT cifrado_id FROM documentos WHERE id=$1", nuevo.ID).Scan(&versionNueva); err != nil || versionNueva == versionInicial {
		t.Fatal("rotación", err)
	}
	reporte.WriteString("- JWT, aislamiento y auditoría por solicitud: correctos\n- cifrado y rotación: originales recuperables\n- idempotencia concurrente y tras reinicio: una sola alta\n")
	// Restauración en una copia física de la base temporal sin tocar la base administrativa.
	detener(cmd)
	cmd = nil
	if err = db.Close(ctx); err != nil {
		t.Fatal(err)
	}
	copia := pgx.Identifier{nombre + "_copia"}.Sanitize()
	if _, err = admin.Exec(ctx, "CREATE DATABASE "+copia+" TEMPLATE "+pgx.Identifier{nombre}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = admin.Exec(ctx, "DROP DATABASE "+copia+" WITH (FORCE)") }()
	dsn.Path = "/" + nombre + "_copia"
	cfg, err = pgx.ParseConfig(dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	guardarClaves(rotada)
	fallido := iniciar()
	if err = fallido.Wait(); err == nil {
		t.Fatal("arranque sin la clave antigua")
	}
	_ = entrada.Close()
	guardarClaves(rotada, claveInicial)
	cmd = iniciar()
	esperar()
	verificarLegado()
	if st, datos, _ := request("GET", "/api/v1/documentos/"+nuevo.ID+"/contenido", lector, nil, ""); st != 200 || !bytes.Equal(datos, contenido) {
		t.Fatal("restauración de clave nueva")
	}
	// Indisponibilidad limitada a esta copia de pruebas.
	if _, err = admin.Exec(ctx, "ALTER DATABASE "+copia+" ALLOW_CONNECTIONS false"); err != nil {
		t.Fatal(err)
	}
	if _, err = admin.Exec(ctx, "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname=$1", nombre+"_copia"); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := request("GET", "/readyz", "", nil, ""); code != 503 {
		t.Fatal("readyz sin base", code)
	}
	if code, _, _ := request("GET", "/healthz", "", nil, ""); code != 200 {
		t.Fatal("healthz sin base", code)
	}
	if _, err = admin.Exec(ctx, "ALTER DATABASE "+copia+" ALLOW_CONNECTIONS true"); err != nil {
		t.Fatal(err)
	}
	esperar()
	detener(cmd)
	cmd = nil
	logs, err := os.ReadFile(logFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	for _, dato := range []string{operador, lector, ajeno, claveInicial, rotada, string(contenido), "postgres://", "fallo de prueba", "sesion="} {
		if bytes.Contains(logs, []byte(dato)) {
			t.Fatal("dato sensible en logs")
		}
	}
	if !bytes.Contains(logs, []byte("faltan claves para documentos existentes")) {
		t.Fatal("fallo de arranque no atribuible a la clave retirada")
	}
	reporte.WriteString("- migración y restauración con ambas claves: correctas\n- PostgreSQL caído: readiness 503 y proceso 200\n")
	golden, err := os.ReadFile("testdata/documental.golden.md")
	if err != nil {
		t.Fatal(err)
	}
	actual := "# Flujo documental\n\n" + reporte.String()
	if strings.ReplaceAll(string(golden), "\r\n", "\n") != actual {
		t.Fatalf("golden distinto\n%s", actual)
	}
}
