# Gestor Documental · Grupo 7

Microservicio de la base común LPS para cargar, consultar, descargar y verificar documentos. Guarda el original en PostgreSQL y firma sus metadatos y su hash con Ed25519. Acepta PDF, PNG, JPEG y texto de hasta 20 MiB.

## Inicio local en Windows

Con Docker Desktop iniciado en modo Linux:

```powershell
./scripts/herramientas.ps1
. ./scripts/activar.ps1
pnpm install --frozen-lockfile
pnpm exec lefthook install
./scripts/iniciar.ps1
```

- [Aplicación de prueba](http://localhost:5170)
- [Swagger UI](http://localhost:5170/api/docs)
- [OpenAPI](contracts/openapi.yaml)

Selecciona `operador` y carga [el archivo de ejemplo](ejemplos/documento.txt). Puedes abrir Swagger desde el mismo puerto para usar esa sesión.

El inicio local crea `.env` y `.secrets/firma.key` si faltan. Conserva la clave junto con la base para poder verificar los documentos existentes. Usa `docker compose stop` para detener el entorno y conservar sus volúmenes.

## Documentación

- [Demo y pruebas](docs/demo.md)
- [Arquitectura](docs/arquitectura.md) y [modos de falla](docs/modos-de-falla.md)
- [Integración](docs/integracion.md) y [contrato de identidad](contracts/externos/README.md)
- [SonarQube local](docs/sonarqube-local.md)

## Imágenes de integración del Grupo 7

Tras superar los controles de CI, cada push a main publica la API y las migraciones
con el SHA completo y el alias `latest`. El tag Git `hito-3` publica el SHA y el
alias `hito-3` sin mover `latest`. Las pull requests solo validan las imágenes.
El frontend se sigue construyendo y analizando en CI.

Para integrar una versión concreta, usa el mismo SHA en ambas referencias.
En PowerShell, desde el commit publicado, comprueba el acceso anónimo con una
configuración temporal de Docker sin credenciales.

```powershell
$sha = git rev-parse HEAD
$config = New-Item -ItemType Directory -Path (Join-Path $env:TEMP ([guid]::NewGuid().ToString()))
docker --config $config.FullName pull "ghcr.io/pingeso-civil/gestor-documental-api:$sha"
docker --config $config.FullName pull "ghcr.io/pingeso-civil/gestor-documental-migrate:$sha"
```

La primera publicación requiere permiso de escritura de paquetes para GitHub Actions.
El administrador debe comprobar la visibilidad pública de ambos paquetes en GHCR.
Si la descarga anónima falla, revisar esa configuración antes de anunciar las referencias
a los grupos consumidores. El resumen del job `imagen` muestra las etiquetas publicadas.
