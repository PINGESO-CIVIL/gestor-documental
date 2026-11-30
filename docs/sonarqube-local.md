# SonarQube local

Con Docker Desktop en modo Linux, ejecuta estos comandos en PowerShell desde la raíz:

```powershell
. ./scripts/activar.ps1
./scripts/iniciar.ps1
./scripts/iniciar.ps1 -Calidad
# Esperar a que http://localhost:9000/api/system/status indique UP.
node scripts/configurar-sonar.mjs
pnpm test
./scripts/probar.ps1
pnpm sonar
node scripts/evidencia-sonar.mjs
```

Las pruebas generan `apps/api/coverage.out` y `apps/web/coverage/lcov.info`. El exportador guarda el SHA, la fecha, las métricas y el Quality Gate en `.artifacts/sonar-evidencia-<sha>.json`.

En el [panel local](http://localhost:9000/dashboard?id=ms-gestor-documental), captura la fecha del análisis, cobertura, duplicación, bugs, vulnerabilidades y estado de los hotspots. Identifica el SHA del análisis junto a la captura.

Los umbrales del DAS para código nuevo son cobertura de al menos 60 %, duplicación menor a 3 %, cero bugs y vulnerabilidades, y 100 % de hotspots revisados. En una instancia nueva, presenta la cobertura como **total** mientras el panel deje sin calcular la de código nuevo.

Las credenciales se guardan en `.secrets/sonar.json`. Para detener la instancia, ejecuta `docker compose -f compose.quality.yaml stop`.
