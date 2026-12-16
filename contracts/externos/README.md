# Contrato de identidad

[`identidad.yaml`](identidad.yaml) es una copia del OpenAPI de [Usuarios y Roles (grupo 6)](https://github.com/PINGESO-CIVIL/usuarios-roles), tomada del commit [`2d5eccc`](https://github.com/PINGESO-CIVIL/usuarios-roles/commit/2d5ecccfd0fd27415ffbd4d6dd017ed895d94fd1).

El Gestor Documental usa el JWKS para verificar los tokens. La configuración y la prueba con el proveedor están en la [guía de integración](../../docs/integracion.md).

## Mock contractual para pruebas aisladas

Prism usa directamente `identidad.yaml` para generar respuestas simuladas y validar solicitudes. Desde la raíz del repositorio, con Docker y Node disponibles:

```bash
docker compose -f contracts/externos/compose.mock-identidad.yaml up -d --wait
node scripts/probar-mock-identidad.mjs
docker compose -f contracts/externos/compose.mock-identidad.yaml down
```

La prueba comprueba el JWKS simulado, una solicitud de sesión conforme al contrato y la respuesta HTTP `422` seleccionada mediante `Prefer: code=422`. También comprueba el rechazo HTTP `422` de una solicitud sin contraseña. Prism indica el campo faltante en sus logs. Para validar firmas, cookies y permisos reales, usa el entorno indicado en la guía de integración.
