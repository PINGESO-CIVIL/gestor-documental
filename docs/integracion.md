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

## Reintentos de carga

El consumidor genera una `Idempotency-Key` por operación de negocio (1 a 128 caracteres ASCII visibles sin espacios) y conserva la misma clave al reintentar. La cabecera es opcional para clientes anteriores. Enviar además el JWT del propietario y `X-Request-Id` para correlación.

El primer POST exitoso devuelve 201. Repetir el mismo nombre normalizado y contenido con la misma clave y propietario devuelve 201 y el mismo ID, incluso después de un reinicio. Cambiar la solicitud devuelve 409. La restricción única en PostgreSQL evita dos escrituras concurrentes. El almacén conserva la huella de la clave durante la vida del documento. Una clave de otro propietario es independiente.

Si se pierde la respuesta, el consumidor conserva su operación pendiente y reintenta con la misma clave antes de confirmar la referencia. Si ya recibió el ID y falla su escritura, debe reconciliar esa referencia sin repetir la carga con una clave distinta. La coordinación de este estado y la traza de tres servicios requieren al consumidor.

## Sesión real de G6 en entorno aislado

`compose.sesion-g6.yaml` utiliza las imágenes de API y migración de G6 fijadas por digest y dos bases temporales independientes. Requiere Docker Compose con soporte de `!override`, las imágenes locales y los archivos de claves creados en el inicio del README. La API de G6 corre en modo test. El script solo contacta con localhost y utiliza la cookie de un login real. No usa `permisos_extra`. Elegir una cuenta de prueba autorizada para consultar el catálogo de G6.

```powershell
. ./scripts/activar.ps1
$env:G6_TEST_DB_PASSWORD = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(24))
if (!(Test-Path .secrets/g6-test.pem)) {
  $rsa = [Security.Cryptography.RSA]::Create(2048)
  [IO.File]::WriteAllText((Join-Path $PWD '.secrets/g6-test.pem'), $rsa.ExportRSAPrivateKeyPem())
  $rsa.Dispose()
}
docker compose -f compose.sesion-g6.yaml up -d --build --wait
$env:G6_TEST_EMAIL = Read-Host 'Correo de prueba de G6'
$env:G6_TEST_PASSWORD = Read-Host 'Contraseña de prueba de G6' -MaskInput
node scripts/probar-sesion-g6.mjs
Remove-Item Env:G6_TEST_PASSWORD
docker compose -f compose.sesion-g6.yaml down
```

El reporte `.artifacts/sesion-g6.json` omite tokens y cookies. Salida 0 cuando el usuario puede listar y cargar, 2 cuando hay sesión válida pero falta autorización, 1 ante fallo de prueba. Solicitar a G6 los permisos ausentes y su asignación al rol acordado. Comprobar por separado el inicio con un usuario lector. El servicio local de desarrollo y el flujo con tokens de desarrollo de CI siguen disponibles para sus respectivas pruebas.
