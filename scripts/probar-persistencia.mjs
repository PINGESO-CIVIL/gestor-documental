import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { createHash, randomUUID } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const cwd = fileURLToPath(new URL('../', import.meta.url))
const proyecto = 'prueba-' + randomUUID()
const informe = { proyecto, fecha: new Date().toISOString(), correcto: false }
const opciones = { cwd, encoding: 'utf8', timeout: 180000 }
const soloConfig = process.argv.includes('--config')
const servicios = ['postgres', 'identidad', 'backend', 'migrate']
const base = `services:
  postgres:
    ports: !reset []
  identidad:
    ports: !override ["127.0.0.1::8080"]
  backend:
    ports: !override ["127.0.0.1::8080"]
    environment:
      API_ENV: dev
      API_MOCKS: "false"
      AUTH_ISSUER: http://identidad:8080
      AUTH_JWKS_URL: http://identidad:8080/jwks
      AUTH_AUDIENCE: documental
`
function ejecutar(args, fallo = false) {
  const input =
    base +
    (fallo ? '  migrate:\n    environment:\n      MIGRATIONS_DIR: /prueba-ausente\n' : '')
  const r = spawnSync(
    'docker',
    ['compose', '-p', proyecto, '-f', 'docker-compose.yaml', '-f', '-', ...args],
    { ...opciones, input },
  )
  if (r.error) throw r.error
  if (r.status !== 0 && !fallo) throw Error(r.stderr.trim() || 'Error de Compose')
  return r
}
function estado(servicio) {
  const id = ejecutar(['ps', '-aq', servicio]).stdout.trim()
  if (!id) return null
  const datos = JSON.parse(
    execFileSync('docker', ['inspect', '--format', '{{json .State}}', id], opciones),
  )
  return datos
}
function url(servicio) {
  const destino = ejecutar(['port', servicio, '8080']).stdout.trim()
  assert.match(destino, /^127\.0\.0\.1:\d+$/)
  return 'http://' + destino
}
async function pedir(origen, ruta, codigo, init = {}) {
  const respuesta = await fetch(origen + ruta, {
    ...init,
    redirect: 'error',
    signal: AbortSignal.timeout(15000),
  })
  assert.equal(respuesta.status, codigo, ruta + ' HTTP ' + respuesta.status)
  return respuesta
}
async function autenticar() {
  const sesion = await pedir(url('identidad'), '/identidad/sesion', 200, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ usuario: 'operador' }),
  })
  return { Authorization: 'Bearer ' + (await sesion.json()).token }
}
const subir = [
  'up',
  '-d',
  '--no-build',
  '--pull',
  'never',
  '--wait',
  '--wait-timeout',
  '100',
  'backend',
]
async function probar() {
  const fallo = ejecutar(subir, true)
  const migracion = estado('migrate')
  assert.notEqual(fallo.status, 0, 'Compose acepto una migracion fallida')
  assert.equal(migracion?.Status, 'exited')
  assert.equal(migracion.ExitCode, 1)
  assert.equal(estado('postgres')?.Health?.Status, 'healthy')
  assert.match(ejecutar(['logs', 'migrate']).stdout, /prueba-ausente/)
  const api = estado('backend')
  assert(
    !api || (api.Status === 'created' && api.StartedAt.startsWith('0001-')),
    'La API llego a iniciar',
  )
  informe.migracionFallida = {
    codigo: migracion.ExitCode,
    backend: api?.Status ?? 'ausente',
  }
  console.log('OK: migracion fallida bloquea el backend')
  ejecutar(['down'])
  ejecutar(subir)
  assert.equal(estado('migrate')?.ExitCode, 0)
  const archivo = Buffer.from('Documento de prueba ' + randomUUID())
  const form = new FormData()
  form.append('archivo', new Blob([archivo], { type: 'text/plain' }), 'prueba.txt')
  const ruta = '/api/v1/documentos'
  const respuesta = await pedir(url('backend'), ruta, 201, {
    method: 'POST',
    headers: await autenticar(),
    body: form,
  })
  const doc = await respuesta.json()
  assert.match(doc.id, /^[a-f0-9-]{36}$/i)
  const sha = createHash('sha256').update(archivo).digest('hex')
  assert.equal(doc.sha256, sha)
  ejecutar(['down'])
  ejecutar(subir)
  const headers = await autenticar()
  const origen = url('backend')
  const recurso = ruta + '/' + doc.id
  const descarga = await pedir(origen, recurso + '/contenido', 200, { headers })
  assert.deepEqual(Buffer.from(await descarga.arrayBuffer()), archivo)
  const firma = await pedir(origen, recurso + '/verificacion', 200, { headers })
  assert.equal((await firma.json()).valida, true)
  informe.persistencia = { id: doc.id, sha256: sha, firmaValida: true }
  console.log('OK: contenido y firma tras recrear los contenedores')
}
const config = JSON.parse(ejecutar(['config', '--format', 'json']).stdout)
assert.equal(config.name, proyecto)
assert.equal(config.volumes['documental-db'].name, proyecto + '_documental-db')
assert(!config.volumes['documental-db'].external)
assert(!config.services.postgres.ports?.length)
assert.equal(
  config.services.backend.depends_on.migrate.condition,
  'service_completed_successfully',
)
for (const nombre of ['identidad', 'backend']) {
  const [puerto] = config.services[nombre].ports
  assert.equal(puerto.host_ip, '127.0.0.1')
  assert(!puerto.published)
}
if (soloConfig) {
  console.log('OK: proyecto, volumen, puertos y dependencias aislados')
} else {
  mkdirSync(cwd + '/.artifacts', { recursive: true })
  informe.commitLocal = execFileSync('git', ['rev-parse', 'HEAD'], opciones).trim()
  informe.imagenes = {}
  for (const servicio of servicios) {
    const imagen = config.services[servicio].image
    const r = spawnSync(
      'docker',
      ['image', 'inspect', '--format', '{{.Id}}', imagen],
      opciones,
    )
    assert.equal(r.status, 0, 'Comprueba Docker y la imagen local ' + imagen)
    informe.imagenes[servicio] = r.stdout.trim()
  }
  try {
    await probar()
    informe.correcto = true
  } catch (error) {
    informe.error = error.message.split('\n')[0]
    throw error
  } finally {
    try {
      ejecutar(['down', '--volumes'])
      informe.limpieza = true
    } catch (error) {
      informe.limpieza = false
      informe.correcto = false
      console.error('Revisar proyecto temporal', proyecto, error.message)
      process.exitCode = 1
    }
    writeFileSync(
      cwd + '/.artifacts/persistencia.json',
      JSON.stringify(informe, null, 2) + '\n',
    )
  }
}
