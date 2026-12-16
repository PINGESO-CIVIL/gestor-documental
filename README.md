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
