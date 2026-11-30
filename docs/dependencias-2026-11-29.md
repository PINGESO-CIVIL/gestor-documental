# Actualizaciones de Dependabot — 29 de noviembre de 2026

Se consolidan las propuestas abiertas del bot, revisando sus versiones y pares
compatibles en lugar de fusionar los PR individualmente sin comprobaciones.

| PR  | Componente                    | Versión incorporada                                     |
| --- | ----------------------------- | ------------------------------------------------------- |
| #1  | pnpm/action-setup             | SHA `ea17c68df8912ef543352723c149a84f56e3d413`          |
| #2  | actions/setup-go              | 7.1.0, fijada por SHA                                   |
| #3  | openapi-fetch                 | 0.17.0                                                  |
| #4  | Huma                          | 2.41.0                                                  |
| #5  | actions/upload-artifact       | 7.0.2, fijada por SHA                                   |
| #6  | pgx                           | 5.13.0                                                  |
| #7  | aquasecurity/trivy-action     | SHA `ed142fd0673e97e23eac54620cfb913e5ce36c25`          |
| #8  | MSW                           | 3.0.7                                                   |
| #9  | keyfunc                       | 3.9.2                                                   |
| #11 | Prettier                      | 3.10.1                                                  |
| #12 | Goose                         | 3.30.1                                                  |
| #13 | Tailwind CSS y su plugin Vite | 4.3.5, ambos alineados                                  |
| #14 | Vitest y coverage-v8          | 5.1.1, ambos alineados                                  |
| #16 | SonarQube Scan Action         | No aplica: se retira del CI por la indicación del curso |

Vitest y su proveedor de cobertura se actualizan juntos para satisfacer sus
peer dependencies. Lo mismo se hace con Tailwind y su plugin. MSW 3 renombra
`onUnhandledRequest` a `onUnhandledFrame`; las pruebas conservan la política
`error`, sin permitir solicitudes desconocidas.

Huma requiere subir la directiva mínima de Go a 1.26.10. El toolchain y las
imágenes continúan en 1.26.11. Su generador elimina ejemplos redundantes de los
parámetros del path, manteniendo los del schema. El contrato y los tipos se
regeneran y se comprueba la compatibilidad con oasdiff.

La configuración de Dependabot agrupa futuras actualizaciones compatibles y
mantiene juntos los paquetes que deben compartir versión. Los cambios mayores
no agrupados continúan requiriendo revisión; no se activa auto-merge.

Tras el traspaso, la acción comercial de Gitleaks exige licencia de organización.
Se sustituye por la CLI oficial 8.30.1, descargada de su release y verificada con
SHA-256. El control se mantiene: escaneo de todo el historial con redacción y
reporte JSON, sin permitir excepciones ni omitir el paso.

Los PR originales siguen abiertos mientras esta consolidación no se fusione.
Un resultado local previo no acredita las versiones nuevas: repetir E2E,
seguridad, imágenes y SonarQube local sobre el commit final. La evidencia debe
identificar el SHA y separar el pipeline de la medición local de SonarQube.

Referencias:

- [Migración oficial de MSW 2 a 3](https://mswjs.io/docs/migrations/2.x-to-3.x)
- [Grupos de Dependabot](https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference#groups)
