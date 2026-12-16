import assert from 'node:assert/strict'

const base = 'http://127.0.0.1:4010'
const jwks = await fetch(`${base}/.well-known/jwks.json`, {
  signal: AbortSignal.timeout(5000),
})
assert.equal(jwks.status, 200, 'GET /.well-known/jwks.json debe responder 200')
const { keys } = await jwks.json()
assert.ok(Array.isArray(keys) && keys.length > 0, 'JWKS simulado debe incluir claves')
for (const clave of keys) {
  assert.equal(clave.kty, 'RSA')
  assert.equal(clave.alg, 'RS256')
  assert.equal(clave.use, 'sig')
  for (const campo of ['kid', 'n', 'e']) {
    assert.equal(typeof clave[campo], 'string', `JWKS: falta el campo ${campo}`)
  }
}
console.log('GET /.well-known/jwks.json → 200, estructura JWKS correcta')

const datosSesion = { correo: 'prueba@example.invalid', contrasena: 'valor-ficticio' }
for (const { caso, datos, esperado, prefer } of [
  { caso: 'solicitud válida', datos: datosSesion, esperado: 200 },
  { caso: 'error declarado', datos: datosSesion, esperado: 422, prefer: 'code=422' },
  { caso: 'sin contraseña', datos: { correo: datosSesion.correo }, esperado: 422 },
]) {
  const sesion = await fetch(`${base}/api/sesiones`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(prefer ? { Prefer: prefer } : {}),
    },
    body: JSON.stringify(datos),
    signal: AbortSignal.timeout(5000),
  })
  assert.equal(sesion.status, esperado, `POST /api/sesiones (${caso})`)
  const respuesta = await sesion.json()
  if (esperado === 200) {
    assert.equal(typeof respuesta.id, 'string')
    assert.equal(typeof respuesta.correo, 'string')
    assert.equal(typeof respuesta.expira_en, 'string')
    assert.ok(!Object.hasOwn(respuesta, 'token'))
  } else {
    assert.match(sesion.headers.get('content-type') ?? '', /application\/problem\+json/)
  }
  console.log(`POST /api/sesiones (${caso}) → ${esperado}`)
}
