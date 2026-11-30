import assert from 'node:assert/strict'
import { readFileSync, writeFileSync, mkdirSync } from 'node:fs'
import { execFileSync } from 'node:child_process'

const raiz = new URL('../', import.meta.url)
const secreto = JSON.parse(readFileSync(new URL('.secrets/sonar.json', raiz), 'utf8'))
const commit = execFileSync('git', ['rev-parse', 'HEAD'], {
  cwd: raiz,
  encoding: 'utf8',
}).trim()
const cambios = execFileSync('git', ['status', '--porcelain'], {
  cwd: raiz,
  encoding: 'utf8',
}).trim()
assert.equal(cambios, '', 'Confirmar los cambios antes de generar evidencia final')
const base = 'http://localhost:9000'
const proyecto = 'ms-gestor-documental'
async function api(ruta) {
  const r = await fetch(`${base}/api/${ruta}`, {
    headers: {
      Authorization: `Basic ${Buffer.from(`${secreto.usuario}:${secreto.password}`).toString('base64')}`,
    },
    signal: AbortSignal.timeout(15000),
  })
  assert(r.ok, `SonarQube ${ruta.split('?')[0]}: HTTP ${r.status}`)
  return r.json()
}
const claves = [
  'coverage',
  'bugs',
  'vulnerabilities',
  'duplicated_lines_density',
  'new_coverage',
  'new_bugs',
  'new_vulnerabilities',
  'new_duplicated_lines_density',
]
const [medidas, analisis, gate, hotspots] = await Promise.all([
  api(`measures/component?component=${proyecto}&metricKeys=${claves.join(',')}`),
  api(`project_analyses/search?project=${proyecto}&ps=1`),
  api(`qualitygates/project_status?projectKey=${proyecto}`),
  api(`hotspots/search?project=${proyecto}&status=TO_REVIEW`),
])
const ultimo = analisis.analyses[0]
assert.equal(
  ultimo?.revision,
  commit,
  'El último análisis debe corresponder al commit actual',
)
const metricas = Object.fromEntries(
  medidas.component.measures.map((m) => [m.metric, Number(m.period?.value ?? m.value)]),
)
for (const clave of ['coverage', 'bugs', 'vulnerabilities', 'duplicated_lines_density'])
  assert(Number.isFinite(metricas[clave]), `Métrica no calculada: ${clave}`)
const codigoNuevoCalculado = claves
  .filter((clave) => clave.startsWith('new_'))
  .every((clave) => Number.isFinite(metricas[clave]))
const cumpleTotal =
  metricas.coverage >= 60 &&
  metricas.bugs === 0 &&
  metricas.vulnerabilities === 0 &&
  metricas.duplicated_lines_density < 3
const cumpleNuevo = codigoNuevoCalculado
  ? metricas.new_coverage >= 60 &&
    metricas.new_bugs === 0 &&
    metricas.new_vulnerabilities === 0 &&
    metricas.new_duplicated_lines_density < 3
  : null
const aprobado =
  gate.projectStatus.status === 'OK' &&
  gate.projectStatus.conditions.length > 0 &&
  cumpleTotal &&
  cumpleNuevo !== false &&
  hotspots.paging.total === 0
const reporte = {
  commit,
  fecha_analisis: ultimo.date,
  fecha_exportacion: new Date().toISOString(),
  proyecto,
  panel: `${base}/dashboard?id=${proyecto}`,
  metricas,
  hotspots_pendientes: hotspots.paging.total,
  gate: gate.projectStatus,
  cumple_umbrales_DAS: aprobado,
  codigo_nuevo_calculado: codigoNuevoCalculado,
  cumple_umbrales_codigo_nuevo: cumpleNuevo,
  observacion_linea_base: codigoNuevoCalculado
    ? null
    : 'Instancia nueva: las métricas de código nuevo aún no están calculadas. Se verifican los mismos umbrales sobre todo el código; no se atribuye la cobertura total a código nuevo.',
  alcance:
    'Análisis local independiente del CI, autorizado por el curso; adjuntar también captura del panel',
}
mkdirSync(new URL('.artifacts/', raiz), { recursive: true })
const nombre = `.artifacts/sonar-evidencia-${commit.slice(0, 7)}.json`
writeFileSync(new URL(nombre, raiz), JSON.stringify(reporte, null, 2) + '\n')
console.log(
  `SonarQube local: cobertura total ${metricas.coverage}%; cobertura nueva ${codigoNuevoCalculado ? metricas.new_coverage + '%' : 'no calculada'}; gate ${gate.projectStatus.status}; reporte ${nombre}`,
)
assert(
  aprobado,
  'No se cumplen los umbrales DAS; conservar el reporte y corregir los hallazgos',
)
