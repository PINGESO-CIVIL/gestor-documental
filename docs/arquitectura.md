# Arquitectura y decisiones

La entrada HTTP y los structs del contrato viven en `internal/api`; las reglas de acceso, validación de archivos y firma en `internal/service`; PostgreSQL en `internal/store`. El store utiliza exclusivamente consultas generadas con sqlc. Los handlers no importan store ni repository. Los datos documentales pertenecen solo al grupo 7.

## Flujo de carga

1. Validar JWT con algoritmo permitido, JWKS, issuer, audience, expiración y subject UUID. Leer permisos del token firmado.
2. Exigir `documentos:operar`; para cookies mutantes exigir Origin igual a FRONTEND_URL.
3. Huma procesa multipart. Limitar el request y leer como máximo 20 MiB + 1; validar nombre, tamaño y tipo detectado del contenido.
4. Generar UUID y SHA-256. Firmar la representación `documental:v1`, id, propietario, nombre, tipo, tamaño y hash, separados por saltos de línea. El nombre no admite controles ni saltos de línea.
5. Cifrar el original y guardar contenido y auditoría en una transacción PostgreSQL. Confirmar solo después del commit. El Store usa la clave de idempotencia por propietario para evitar duplicados.

Los archivos son inmutables. Listado, consulta, descarga y verificación exigen `documentos:leer` y filtran por propietario en SQL. Un documento ajeno responde 404. El lector y el operador de demostración comparten subject para mostrar permisos de rol sobre el mismo propietario; el usuario ajeno tiene otro subject.

## Persistencia y firmas

Contenido cifrado en bytea; metadatos e integridad en la misma fila. Fechas timestamptz y tamaños bigint. Esta elección evita inconsistencias entre un filesystem y la base y es suficiente para archivos de 20 MiB en el alcance académico. No representa una solución para archivos masivos.

Ed25519 firma desde el servicio; no se afirma que sea firma personal ni firma electrónica avanzada. La clave privada se monta de solo lectura desde `.secrets/firma.key`. El id de clave deriva del hash de su clave pública. Las firmas sobreviven reinicios mientras se conserve esa clave. La primera versión no ofrece rotación automática: reemplazar la clave rompe la verificación de documentos anteriores. Respaldar base y clave juntas; validar restauración antes de cambios operativos.

## Microcomponentes

`CargaDocumental` y `Documentos` son componentes React independientes. Reciben baseUrl y contexto por props, sin importar entre sí ni exigir router, layout o estado global. Sus clientes se generan/tipan desde OpenAPI y cada fetch vive en un archivo `.api.ts`. Los estilos de la librería se limitan a `.documental-ui`; la app de demostración tiene estilos propios.

No se implementan carpetas, eliminación, versiones, compartición ni firma de personas. Ampliaciones requieren revisar contrato y modos de falla.

## Cifrado y recuperación

El Store usa AES-256-GCM. El campo `contenido` incluye nonce aleatorio de 12 bytes y etiqueta de 16 bytes. El tamaño público corresponde al original. El identificador, el propietario y la firma se autentican como datos asociados. Los metadatos, el hash y la firma permanecen consultables. Una descarga exige descifrado, hash y firma válidos. Si el contenido está alterado, la verificación devuelve `valida: false` y la descarga falla con 503.

1. Respaldar PostgreSQL y custodiar por separado los archivos de firma y cifrado. Detener escrituras durante la actualización. Conservar la firma Ed25519 de la versión anterior.
2. Aplicar Goose antes de iniciar la API. La migración 00002 distingue las filas heredadas y bloquea nuevas escrituras en claro. La API verifica la firma de cada original antes de cifrarlo en una transacción independiente. Si se interrumpe, al reiniciar continúa con las pendientes. Una firma inválida bloquea el inicio. En bases grandes prever el tiempo de conversión. Conservar la copia previa hasta verificar la recuperación.
3. Comprobar en PostgreSQL que `SELECT count(*) FROM documentos WHERE cifrado_id = ''` devuelva cero. Descargar y verificar un documento anterior y uno nuevo. Los respaldos anteriores y los datos históricos de PostgreSQL pueden contener originales sin cifrar.
4. Para rotar, anteponer en `ENCRYPTION_KEYS_FILE` una nueva clave aleatoria de 32 bytes en base64, una por línea, y conservar las anteriores. Recrear el contenedor para renovar el montaje. La primera clave cifra nuevas altas. El identificador deriva del SHA-256 de la clave. Rotar antes de 2³² cifrados por clave. Esta rotación no vuelve a cifrar documentos existentes.
5. Para recuperar, restaurar la base en un entorno aislado con las claves de todas las versiones utilizadas. El inicio exige las versiones necesarias y la clave de firma original. Una clave nueva no recupera archivos anteriores. El E2E comprueba esta condición sobre una copia de la base de prueba.
