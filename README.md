# Gestor Documental · Grupo 7

Microservicio de la base común LPS para cargar, consultar, descargar y verificar documentos. Cifra el contenido con AES-256-GCM en PostgreSQL y firma sus metadatos y su hash con Ed25519. Acepta PDF, PNG, JPEG y texto de hasta 20 MiB.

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

El inicio local crea `.env`, `.secrets/firma.key` y `.secrets/cifrado.keys` cuando faltan. Antes de actualizar una base con datos, respalda la base y sus claves por canales separados. Si perdiste una clave, restaura la original antes de iniciar. Lee la [guía de migración y rotación](docs/arquitectura.md#cifrado-y-recuperación). Usa `docker compose stop` para detener el entorno y conservar sus volúmenes.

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

## Validación local de infraestructura

Desde la raíz del repositorio, en PowerShell, activa las herramientas y ejecuta
las comprobaciones que necesites.

```powershell
. ./scripts/activar.ps1
./scripts/probar-gitleaks.ps1
./scripts/validar-infraestructura.ps1
node scripts/probar-persistencia.mjs --config
node scripts/probar-persistencia.mjs
```

- Gitleaks intenta confirmar un secreto sintético en un repositorio temporal y
  comprueba que el hook lo rechace. El registro queda en `.artifacts/gitleaks-*/`.
- La validación de infraestructura consulta los servicios ya iniciados por
  `scripts/iniciar.ps1` y guarda el resultado en `.artifacts/infraestructura.json`.
- La opción `--config` verifica el aislamiento sin iniciar contenedores.
- La prueba completa necesita Docker Desktop, el entorno local configurado,
  la clave de firma y las imágenes locales de PostgreSQL, migraciones, identidad
  y backend. Reutiliza las imágenes sin reconstruirlas ni descargarlas.

La prueba crea un proyecto Compose temporal con puertos locales dinámicos y
un volumen propio. Primero fuerza un fallo del migrador y verifica que bloquea
el inicio de la API. Después carga un documento, recrea los contenedores
conservando el volumen y verifica los bytes descargados y la firma. Al finalizar
intenta eliminar el proyecto y su volumen temporal. El informe de la ejecución
queda en `.artifacts/persistencia.json`. El SHA local identifica el código de la
prueba. Los identificadores de imagen indican qué artefactos se usaron.
