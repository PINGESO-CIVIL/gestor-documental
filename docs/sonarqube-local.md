# Evidencia SonarQube local

El 29 de noviembre se incorporó la indicación del equipo del curso: se acepta
una instancia local y sus resultados aunque el análisis no esté automatizado en
GitHub Actions. Se retira únicamente el scan remoto del CI, no la obligación de
demostrar calidad ni sus umbrales.

## Repetir el análisis

Con Docker Desktop Linux iniciado, desde PowerShell 7 en la raíz:

```powershell
. ./scripts/activar.ps1
./scripts/iniciar.ps1
./scripts/iniciar.ps1 -Calidad
# Esperar http://localhost:9000/api/system/status con status UP.
node scripts/configurar-sonar.mjs
pnpm test
./scripts/probar.ps1
pnpm sonar
node scripts/evidencia-sonar.mjs
```

El configurador conserva las credenciales y el proyecto existentes; no los
publica. Las pruebas Go generan cobertura desde el binario instrumentado contra
PostgreSQL real. El escáner lee esa cobertura y el reporte LCOV del frontend.

## Qué conservar para el ayudante

- SHA del commit analizado y árbol de trabajo limpio.
- Captura del panel en <http://localhost:9000/dashboard?id=ms-gestor-documental>,
  mostrando el resultado del Quality Gate, cobertura, bugs, vulnerabilidades,
  duplicación y estado de hotspots.
- Resumen del análisis con fecha, SHA y métricas exportadas; guardar los reportes
  originales de cobertura junto con él.
- Enlace al pipeline de GitHub de ese mismo commit. Un CI verde no sustituye el
  resultado local de SonarQube.

La cobertura nueva debe ser al menos 60%, duplicación menor a 3%, cero bugs y
vulnerabilidades nuevas y todos los hotspots revisados. No modificar la línea
base, omitir código ni bajar umbrales para aprobar. Si cambia el commit, repetir
el análisis: los porcentajes históricos no prueban el estado actualizado.

La captura debe mostrar resultados, nunca la pantalla de credenciales, cookies,
tokens ni `.secrets/sonar.json`. No adjuntar secretos a releases o issues.

`evidencia-sonar.mjs` guarda `.artifacts/sonar-evidencia-<sha>.json` sin
credenciales. Rechaza un árbol con cambios pendientes o un análisis de otro
commit y comprueba los umbrales medidos, además del estado del gate. La captura
de pantalla del panel se conserva junto a ese JSON.

Si Docker se reinstaló sin conservar los volúmenes de SonarQube, el primer
análisis establece una nueva línea base: las métricas de código nuevo pueden
no estar calculadas. No llamar «cobertura nueva» a la cobertura total. El gate
comprueba además los mismos umbrales sobre todo el código, y el exportador
registra ese alcance y la ausencia de métricas nuevas explícitamente. Un gate
sin condiciones evaluadas no se acepta como evidencia suficiente.
