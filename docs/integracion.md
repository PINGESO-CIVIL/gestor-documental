# Integración entre grupos

## Grupo 6: identidad

El [contrato de identidad](../contracts/externos/README.md) describe el proveedor de Usuarios y Roles. La API verifica tokens RS256 con su JWKS, issuer `pingeso-identidad`, audience `pingeso` y un `sub` UUID. Acepta el JWT por `Authorization: Bearer` o en la cookie `sesion`.

| Identidad de prueba | Permisos                               | Acceso                                                                 |
| ------------------- | -------------------------------------- | ---------------------------------------------------------------------- |
| Operador            | `documentos:leer`, `documentos:operar` | Carga y consulta sus documentos.                                       |
| Lector              | `documentos:leer`                      | Consulta, descarga y verifica sus documentos. La carga devuelve `403`. |
| Usuario ajeno       | Permiso de lectura, distinto `sub`     | Consultar el documento de otro propietario devuelve `404`.             |

La API concede acceso según los permisos firmados y el propietario. En la demo local, `identidad-dev` emite los tokens de prueba.

### Probar con Usuarios y Roles

Desde PowerShell, con el entorno local preparado:

```powershell
# Solo si todavía no existe la copia local:
git clone https://github.com/PINGESO-CIVIL/usuarios-roles.git .artifacts/usuarios-roles
git -C .artifacts/usuarios-roles checkout --detach 2d5ecccfd0fd27415ffbd4d6dd017ed895d94fd1
docker compose -f docker-compose.yaml -f compose.integracion.yaml up -d --build identidad-grupo6-db identidad-grupo6
# Esperar hasta que este comando responda 200:
(Invoke-WebRequest http://localhost:5161/.well-known/jwks.json).StatusCode
docker compose -f docker-compose.yaml -f compose.integracion.yaml up -d --wait backend frontend
node scripts/demo.mjs --grupo6
```

El reporte queda en `.artifacts/demo-grupo6.json`. Esa versión del proveedor emite los permisos documentales mediante `permisos_extra` en su endpoint de desarrollo. Para integrar la sesión del cliente, acuerden con el grupo 6 qué roles reciben esos permisos.

Para volver a la identidad local:

```powershell
docker compose up -d --wait backend frontend
docker compose -f docker-compose.yaml -f compose.integracion.yaml stop identidad-grupo6 identidad-grupo6-db
```

## Grupo 5: consumidor

Compartir `contracts/openapi.yaml` de una versión publicada. Cargar con POST multipart `/api/v1/documentos`, campo `archivo`; reenviar el JWT del usuario y X-Request-Id. La respuesta 201 contiene id, propietario, nombre, tipo, tamaño, sha256, firma, clave_id y creado_en. No acceder a PostgreSQL del grupo 7.

Consulta y descarga solo son posibles para el propietario con permiso de lectura. El grupo 5 debe reenviar la identidad de ese propietario. Los errores usan application/problem+json; 401 sesión, 403 permiso, 404 documento inaccesible, 413 tamaño, 422 validación, 503 dependencia no disponible.

## Microcomponentes para grupos cliente

```tsx
import {CargaDocumental,Documentos} from '@pingeso-civil/ms-gestor-documental-ui'
import '@pingeso-civil/ms-gestor-documental-ui/style.css'
// Montarlos por separado; el contenedor coordina revision con alCargar.
<CargaDocumental baseUrl="" puedeCargar={permisos.includes('documentos:operar')} alCargar={recargar}/>
<Documentos baseUrl="" revision={revision}/>
```

El host debe servir la API por el mismo origen y gestionar su sesión real. Para un origen distinto se necesita acordar CORS, cookies y CSRF; la versión inicial no habilita CORS indiscriminado. El paquete declara contrato API 1.0.0. La app local y el selector de identidades no se exportan.

## Auditoría

Cada creación registra actor, acción, documento, timestamp y request_id en PostgreSQL. Los logs JSON de HTTP no contienen archivos, cookies ni tokens.
