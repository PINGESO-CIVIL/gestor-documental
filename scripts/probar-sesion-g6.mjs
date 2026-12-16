import assert from 'node:assert/strict'
import { randomUUID } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'

const correo = process.env.G6_TEST_EMAIL
const contrasena = process.env.G6_TEST_PASSWORD
assert(
  correo && contrasena,
  'Configura G6_TEST_EMAIL y G6_TEST_PASSWORD para la cuenta de prueba de G6',
)
const identidad = 'http://127.0.0.1:15161'
const documental = 'http://127.0.0.1:15171'
const solicitar = (url, options) =>
  fetch(url, { ...options, redirect: 'error', signal: AbortSignal.timeout(8000) })
const login = await solicitar(identidad + '/api/sesiones', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ correo, contrasena }),
})
assert.equal(login.status, 200, 'Falló la sesión de prueba de G6')
const sesion = login.headers.getSetCookie().find((v) => v.startsWith('sesion='))
assert(sesion, 'Falta cookie de sesión')
for (const atributo of ['httponly', 'secure', 'samesite=lax']) {
  assert(
    sesion
      .toLowerCase()
      .split(';')
      .map((v) => v.trim())
      .includes(atributo),
    'Falta atributo de sesión ' + atributo,
  )
}
const cookie = sesion.split(';')[0]
const permisos = await solicitar(identidad + '/api/permisos', { headers: { cookie } })
assert.equal(
  permisos.status,
  200,
  'Usa una cuenta de prueba que pueda consultar el catálogo de G6',
)
const catalogo = (await permisos.json()).datos.map((p) => p.codigo)
const faltantes = ['documentos:leer', 'documentos:operar'].filter(
  (p) => !catalogo.includes(p),
)
const id = randomUUID()
const headers = { cookie, 'X-Request-Id': id, Origin: 'http://localhost:5170' }
const ruta = documental + '/api/v1/documentos'
const listado = await solicitar(ruta, { headers })
assert.equal(listado.headers.get('x-request-id'), id)
const form = new FormData()
form.append(
  'archivo',
  new Blob(['archivo de integración'], { type: 'text/plain' }),
  'integracion.txt',
)
const carga = await solicitar(ruta, {
  method: 'POST',
  headers: { ...headers, 'Idempotency-Key': id },
  body: form,
})
for (const [res, permiso, ok] of [
  [listado, 'documentos:leer', 200],
  [carga, 'documentos:operar', 201],
]) {
  if (faltantes.includes(permiso)) assert.equal(res.status, 403)
  else assert([ok, 403].includes(res.status))
  if (res.status === 403)
    assert(res.headers.get('content-type')?.includes('application/problem+json'))
}
const resultado = {
  login: login.status,
  atributosCookie: true,
  catalogo,
  faltantes,
  listado: listado.status,
  carga: carga.status,
  request_id: id,
  autorizado: listado.ok && carga.ok,
}
mkdirSync('.artifacts', { recursive: true })
writeFileSync('.artifacts/sesion-g6.json', JSON.stringify(resultado, null, 2) + '\n')
console.log(resultado)
if (!resultado.autorizado) process.exitCode = 2
