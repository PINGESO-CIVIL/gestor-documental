-- +goose Up
-- El identificador vacío marca exclusivamente filas anteriores al cifrado.
ALTER TABLE documentos DROP CONSTRAINT documentos_check;
ALTER TABLE documentos ADD COLUMN cifrado_id text NOT NULL DEFAULT '';
ALTER TABLE documentos ALTER COLUMN cifrado_id DROP DEFAULT;
ALTER TABLE documentos ADD COLUMN idempotencia bytea;
ALTER TABLE documentos ADD CONSTRAINT documentos_longitud CHECK (
 (cifrado_id = '' AND octet_length(contenido) = tamano) OR
 (cifrado_id <> '' AND octet_length(contenido) = tamano + 28)
);
-- Las filas antiguas se convierten al iniciar la API. No admitir nuevas en claro.
ALTER TABLE documentos ADD CONSTRAINT documentos_cifrados CHECK (cifrado_id <> '') NOT VALID;
CREATE UNIQUE INDEX documentos_reintento ON documentos(propietario, idempotencia);
CREATE INDEX documentos_sin_cifrar ON documentos(id) WHERE cifrado_id = '';
CREATE INDEX auditoria_documento ON auditoria(documento_id);

-- +goose Down
-- Rechazar una reversión que pierda las versiones de clave o las claves de reintento.
ALTER TABLE documentos ADD CONSTRAINT documentos_check CHECK (octet_length(contenido) = tamano);
ALTER TABLE documentos ADD CONSTRAINT sin_reintentos CHECK (idempotencia IS NULL);
DROP INDEX auditoria_documento;
DROP INDEX documentos_reintento;
ALTER TABLE documentos DROP COLUMN cifrado_id;
ALTER TABLE documentos DROP COLUMN idempotencia;
