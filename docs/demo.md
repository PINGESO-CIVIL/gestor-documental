# Demo y pruebas

Levanta el servicio con el [inicio local](../README.md#inicio-local-en-windows). Utiliza `ejemplos/documento.txt` para las cargas de prueba.

## Hito 1: contrato

```powershell
$env:API_MOCKS = 'true'
docker compose up -d --wait backend frontend
node scripts/demo.mjs --mocks
Remove-Item Env:API_MOCKS
```

En [Swagger](http://localhost:5170/api/docs), selecciona `operador` desde la app y ejecuta `POST /api/v1/documentos`. Con el ID devuelto puedes consultar los metadatos, descargar el ejemplo y verificarlo. El backend devuelve datos de ejemplo. El reporte queda en `.artifacts/demo-mocks.json`.

El [contrato externo de identidad](../contracts/externos/README.md) se documenta por separado.

## Hito 2: PostgreSQL

```powershell
$env:API_MOCKS = 'false'
docker compose up -d --wait backend frontend
node scripts/demo.mjs
Remove-Item Env:API_MOCKS
```

La demo usa el token de `identidad-dev`. Como `operador`, la carga devuelve `201` y se puede descargar y verificar el archivo. Como `lector`, la carga devuelve `403`. Como `ajeno`, consultar el documento devuelve `404`. El reporte queda en `.artifacts/demo-real.json`.

Las [migraciones](../apps/api/db/migrations) se ejecutan al levantar Compose. Para ver los logs JSON:

```powershell
docker compose logs --tail 10 backend
```

## Pruebas

```powershell
pnpm verify
./scripts/probar.ps1
./scripts/probar.ps1 -Mutacion
```

El E2E compara el [golden](../apps/api/e2e/testdata/documental.golden.md), que incluye seis cargas concurrentes. La mutación quita temporalmente el filtro de propietario y comprueba que el E2E detecte el acceso ajeno. El script restaura el filtro y guarda el log en `.artifacts/mutacion.log`.

Para las pruebas de navegador, instala Chromium con `pnpm --filter @pingeso-civil/ms-gestor-documental-ui exec playwright install chromium` y ejecuta `pnpm test:e2e:web`.

`node scripts/seguridad.mjs` genera los reportes de Trivy y los SBOM en `.artifacts/`. La [guía de SonarQube](sonarqube-local.md) indica cómo generar la cobertura y exportar las métricas.

Para detener el entorno de la demo, ejecuta `docker compose stop`.
