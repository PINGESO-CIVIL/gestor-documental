-- name: CrearDocumento :execrows
INSERT INTO documentos(id,propietario,nombre,tipo,tamano,contenido,hash,firma,clave_id,creado_en,cifrado_id,idempotencia)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
ON CONFLICT (propietario,idempotencia) DO NOTHING;

-- name: AuditarCarga :exec
INSERT INTO auditoria(documento_id,actor,accion,request_id) VALUES($1,$2,'documento.creado',$3);

-- name: ObtenerDocumento :one
SELECT * FROM documentos WHERE id=$1 AND propietario=$2;

-- name: ListarDocumentos :many
SELECT id,propietario,nombre,tipo,tamano,hash,firma,clave_id,creado_en FROM documentos
WHERE propietario=$1 ORDER BY creado_en DESC,id LIMIT $2 OFFSET $3;

-- name: BuscarReintento :one
SELECT * FROM documentos WHERE propietario=$1 AND idempotencia=$2;

-- name: PendienteCifrado :one
SELECT * FROM documentos WHERE cifrado_id='' ORDER BY id LIMIT 1 FOR UPDATE;

-- name: CifrarExistente :exec
UPDATE documentos SET cifrado_id=$2,contenido=$3 WHERE id=$1 AND cifrado_id='';

-- name: ClavesEnUso :many
SELECT DISTINCT cifrado_id,clave_id FROM documentos WHERE cifrado_id<>'';
