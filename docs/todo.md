# Soundsync — tracking

Único archivo de tracking. Los `planV<x>.md` no se mueven.

Estado: `todo` | `doing` | `done` | `blocked`  
Última actualización: 2026-12-23.

Las cuatro fases están cerradas y `v0.3.0` está publicado (2026-12-23). Lo cerrado va resumido: qué se decidió y por qué. El detalle de cada prueba y medición está en el historial: `git show 5855049:docs/todo.md`.

## Pendiente

No queda trabajo de código. Lo que sigue es de la máquina de Windows del autor.

| ID | Item | Estado | Qué falta |
|---|---|---|---|
| R.39 | Artefactos viejos en la máquina de Windows | todo | Ignorados por git: `gui/bin/soundsync-gui.exe` del 2026-11-02 (engaña si se abre para probar), `gui/bin/unused.icns`, `.playwright-mcp/` y `gui/frontend/e2e/test-results`. Desde R.24 también `gui/frontend/e2e/node_modules`, el enlace al kit |
| I.3 | WSL Debian sin DNS | blocked | `/etc/resolv.conf` apunta a un archivo que no existe (red `mirrored`). Ahí no corren `-race`, el `.deb` ni el `.msi`; en CI sí |

Opcional: probar el `.deb` con cuentas reales en la VM Debian 13.

### Riesgos abiertos

- **Smart App Control:** en un Windows 11 instalado de cero que lo tenga encendido, un exe o `.msi` sin firma probablemente se bloquea sin opción de abrirlo. No se puede probar aquí (está apagado).
- **Spotify, 2027-01-07:** entran en vigor los Developer Terms y la Policy nuevos. Los textos van desde `v0.2.0`; `v0.1.0` no los tiene, pero avisa de la actualización.
- **Wails v3** es estable desde el 2026-10-26 y va fijo en 3.1.0: leer las notas antes de subirlo.
- **Linux:** probado en Debian 13 y Ubuntu 24.04. Ubuntu 22.04 no trae `libwebkitgtk-6.0`; otras distribuciones, sin probar.
- **Límites de YouTube sin verificar en real** (R.19): si rechaza `<` o `>` en el nombre de una playlist, y si cuenta caracteres, bytes o unidades UTF-16.
- El aviso de versión puede retrasar hasta 2 s el arranque de `shell` con red lenta.
- Coincidencias por revisar escuchando, de las pruebas reales: "Baby One More Time" (video de letra) y "Don't Stop Me Now" (salió "...Revisited", probablemente otra versión).

## Para retomar

- **Comandos:** `go run ./cmd/soundsync shell` y, dentro, `spotify playlists`, `youtube add <playlist>...`, `exit`. La lista completa está en el README.
- **Sin cuentas ni quota:** `go run -tags e2e ./cmd/soundsync shell` y, en `gui/`, `wails3 task build:e2e` usan servicios falsos. `SOUNDSYNC_E2E_SCENARIO` (CLI) o `-scenario` (GUI) eligen el mundo de `fakeapi.World`. Con esa build de la GUI, `pnpm run e2e` en `gui/frontend` corre los E2E; solo piden Chrome instalado.
- **Playlists reales de prueba:** "Soundsync test" (Spotify y YouTube) se conserva. "Covers" tiene una corrección manual del autor.
- **Quota:** 100 búsquedas y 10,000 unidades al día; se reinicia a medianoche, hora del Pacífico. Soundsync lleva la cuenta del día en `youtube-quota`, en la carpeta de configuración (I.21), y la app la muestra en todas las pantallas (I.22). Medido en real (T.18): 28 canciones nuevas costaron 28 búsquedas y unas 1,450 unidades; de 69 ya copiadas, 20 usaron una búsqueda.
- **Ubuntu 24.04 del autor:** Go 1.26.11 en `~/.local/go1.26.11/bin` y `wails3` en `~/go/bin`, los dos fuera del PATH. Node viene de `pnpm env` (no hay `npm`). El perfil AppArmor `/etc/apparmor.d/soundsync-gui-dev` solo cubre `gui/bin/soundsync-gui`; el propio archivo dice cómo quitarlo. `gh` viene del repositorio oficial: el de Ubuntu no trae `gh attestation`.
- **IA:** no pegar respuestas reales, salidas de `soundsync spotify`, reportes ni logs con playlists (S.5).

### Cómo se publica un release

1. Si cambió `release.yml`, su PR ya ensayó el release completo como `v0.0.0`, sin publicar. Sin ese ensayo, los errores del workflow solo salen al crear el tag.
2. Crear el tag `vX.Y.Z` en `main` con CI verde. El workflow deja un **borrador**, que solo ve el autor. Si falla antes de publicar, se arregla con un PR y el tag se borra y se recrea; con el release ya publicado, se saca otra versión.
3. Revisar el borrador: archivos, `sha256sum -c SHA256SUMS`, versión de cada paquete y `gh attestation verify <archivo> --repo CharlyCeballos/soundsync`.
4. Instalar el `.msi` del borrador en Windows y hacer una copia real: CI no abre la ventana de Windows.
5. Escribir las notas para usuarios, en inglés y español: las automáticas solo listan PRs. Se ponen con `gh release edit vX.Y.Z --notes-file <archivo>`; el enlace del borrador cambia al editarlo.
6. Publica el autor. Desde ese momento las versiones anteriores avisan de la actualización. Comprobar sin iniciar sesión que es el más reciente y que los archivos se descargan.

## Cerrado

### Fase 0 — Cuentas (2026-10-26)

| ID | Item | Estado | Decisión |
|---|---|---|---|
| 0.1 | App de Spotify + redirect loopback | done | Dueño con Premium y hasta 5 usuarios. La cuota extendida pide una organización con 250 mil usuarios activos al mes, así que se queda en ese nivel |
| 0.2 | Proyecto de Google Cloud + YouTube Data API | done | Google bloquea el login en navegadores automatizados: la consola se maneja a mano |
| 0.3 | Cliente OAuth Desktop + PKCE | done | Cada usuario trae el suyo: las credenciales no pueden ir en el repo ni en un binario público (YT Policies III.D.1). El secret se muestra una sola vez y se exige aun con PKCE |
| 0.4 | Scopes mínimos en el README | done | |
| 0.5 | `.env.example` + gitignore de secretos | done | |
| 0.6 | Revisión de los términos de Spotify | done | Permitido: Policy III.9, transferir los datos de las playlists del usuario. Cláusulas en `docs/compliance.md` |
| 0.7 | Revisión de los términos de YouTube | done | Cláusulas en `docs/compliance.md` |

### Fase 1 — Spike CLI (GO del autor, 2026-10-30)

| ID | Item | Estado | Decisión |
|---|---|---|---|
| 1.1 | Módulo Go: `cmd/soundsync` + `internal/` | done | Motor sin Wails. `config check` dice qué falta, nunca los valores |
| 1.2 | OAuth PKCE de Spotify (loopback) | done | Tokens solo en RAM. Un `/callback` sin `state` o con uno ajeno se rechaza sin terminar el login: en real llegó uno antes que el redirect de Spotify y lo abortaba |
| 1.3 | OAuth PKCE de Google (loopback) | done | `GOOGLE_CLIENT_SECRET` obligatorio. Muestra el canal antes de escribir (Policies III.C.2) y revoca al salir |
| 1.4 | Listar playlists de Spotify | done | `/me/playlists` y `/playlists/{id}/items`. Las seguidas ajenas se saltan y se reportan. El token solo viaja a `api.spotify.com` |
| 1.5 | Crear playlist + marker `soundsync:spotify:<id>` | done | El marker en la descripción hace que repetir la copia no duplique nada. Privada por defecto; canal, plan y `y/N` antes de escribir |
| 1.6 | Buscar e insertar canciones | done | Quota (cambio de Google del 2026-10-15): `search.list` = 1 unidad + 1 de las 100 búsquedas diarias; `playlistItems.insert` = 50 unidades, sin variante por lote |
| 1.7 | Go/no-go por quota y calidad | done | Topic > VEVO > primer resultado, por fidelidad al audio del álbum: 15 de 15 correctas escuchando. El cuello de botella son las búsquedas. Pospuesto: guardar el ID de Spotify en `contentDetails.note` |
| 1.8 | `planV2.md` | done | Aviso de versión en vez de auto-update (3.5). Sin `forget`: no hay datos locales que borrar |

### Fase 2 — CLI usable (2026-11-01)

| ID | Item | Estado | Decisión |
|---|---|---|---|
| 2.1 | Resolver el destino | done | Con marker, se usa. Mismo nombre sin marker: pregunta si adoptarla (agrega el marker a su descripción y esa vez no quita nada) o crear otra. Con `--yes`, la duda detiene todo antes de buscar |
| 2.2 | ~~Caché local `map.json`~~ | done | Descartada: los datos de YouTube no se guardan más de 30 días (Policies III.E.4.c) y el marker basta |
| 2.3 | Match: Topic > VEVO > primer resultado | done | Decidido en 1.7 |
| 2.4 | Canciones y videos repetidos | done | Mismo video = un solo ítem, y se reporta |
| 2.5 | Diff: agregar lo que falta, quitar lo que sobra | done | Un comando y una confirmación. Las corridas parciales (`--limit`) y la de adopción no quitan nada |
| 2.6 | Reintentar lo no encontrado | done | No entra a la caché de 2.16, así que la siguiente corrida lo busca otra vez |
| 2.7 | Tope de 5,000 videos | done | Lo que pasa del tope se deja fuera y se reporta. Límite conocido: inserta antes de quitar, así que en el tope exacto YouTube rechaza y la corrida se detiene limpia |
| 2.8 | Presupuesto de búsquedas (`--max-searches`) | done | Al agotarse, lo encontrado se escribe y lo demás espera a la siguiente corrida. Es del día desde I.21 |
| 2.9 | `--privacy`, `--lang` y progreso | done | Catálogo en `internal/i18n`: la llave es el texto en inglés. Idioma del sistema; si no es español ni inglés, español. Un test exige que cada mensaje tenga traducción |
| 2.10 | Reporte CSV/JSON bajo demanda | done | Nunca sobrescribe. Atribución en cada fila (Policy II.4). Las celdas que empiezan con `= + - @` se neutralizan |
| 2.11 | Pruebas sin red en CI | done | Fakes HTTP de los dos servicios; actions fijadas por SHA |
| 2.12 | Destino borrado: se vuelve a crear | done | Sin marker en la lista, es como la primera vez |
| 2.13 | Destino renombrado: la misma playlist | done | El marker manda sobre el título |
| 2.14 | Revocar el token de Google al terminar | done | Policies III.D.2. Spotify no tiene endpoint para revocar |
| 2.15 | Aceptar las políticas en el primer uso | done | Solo se guarda la versión aceptada; una nueva vuelve a preguntar. Los términos los acepta el autor, nunca Claude. Ojo: el `!` de Claude Code no tiene stdin y el `[y/N]` lo toma como rechazo |
| 2.16 | Caché de matches en memoria | done | Repetir `add` en la misma sesión cuesta 0 búsquedas. Nada a disco |
| 2.17 | Respetar las correcciones manuales | done | Un video suelto que parece ser la canción se queda, y el match no se agrega. La regla vigente es la de R.20 |
| 2.18 | Más resultados por búsqueda | done | Medido: la regla de 1.7 sobre 50 resultados empeora 5 de 8 casos (versiones en vivo, otros intérpretes). Variante segura: entre los 50, el Topic propio del artista con duración ±5 s; si no hay, la regla de 1.7 sobre los primeros 5 |
| 2.19 | Copias de varios días sin volver a buscar | done | Un video ya copiado cuenta como la canción si coinciden título, primer artista y duración ±5 s (`videos.list`, 1 unidad por cada 50) |

### Fase 3 — Empaque de la CLI (2026-11-02)

| ID | Item | Estado | Decisión |
|---|---|---|---|
| 3.1 | Release de Windows (zip) | done | Workflow propio, sin dependencias: el tag deja un borrador y publica el autor. Sin firma: SmartScreen avisa y deja continuar |
| 3.2 | Release `.deb` de la CLI | done | Lee `./.env` y, si no existe, el de la carpeta de configuración del usuario. Probado en Debian 13 |
| 3.3 | README en inglés y español | done | Sin logos y con aviso de no afiliación |
| 3.4 | LICENSE | done | MIT |
| 3.5 | Aviso de versión nueva | done | Consulta GitHub con 2 s de límite y solo muestra un enlace de este repo. Las builds `dev` no consultan |

### Fase 4 — GUI (2026-11-02)

Diseño y desviaciones: `docs/specs/2026-11-02-phase4-gui-design.md`.

| ID | Item | Estado | Decisión |
|---|---|---|---|
| 4.1 | Wails v3 o v2 | done | v3: v2 pide `webkit2gtk-4.0`, que Debian 13 no trae |
| 4.2 | Ventana, configuración, consentimiento y logins | done | Motor compartido con la CLI en `internal/`; backend sin Wails en `internal/desktop`; `gui/` es un módulo aparte |
| 4.3 | Elegir, revisar y copiar | done | Las marcas de Spotify y YouTube nunca comparten vista. Nada se escribe hasta "Escribir en YouTube". CSP estricta; los enlaces salen por la lista permitida del backend |
| 4.4 | Playlist con el mismo nombre | done | Pregunta en línea, no modal; buscar espera la respuesta |
| 4.5 | Reporte bajo demanda | done | El mismo modelo que `--report`, con el diálogo nativo |
| 4.6 | `.msi` y `.deb` de la GUI | done | `gui/build/package.sh` en Debian 13. El `.msi` se arma con wixl (sin EULA) y se instala por usuario, sin administrador |

### Pruebas

| ID | Item | Estado | Resultado |
|---|---|---|---|
| T.1 | Unit: marker, diff y repetidos | done | `internal/transfer` |
| T.2 | Unit: orden de los matches | done | `internal/match` |
| T.3 | Manual: playlist de 5 canciones | done | Fase 1 (1.6, 1.7) |
| T.4 | Manual: copiar otra vez lo mismo | done | 0 escrituras |
| T.5 | Manual: una canción nueva en Spotify | done | 1 búsqueda y 1 video |
| T.6 | Manual: una canción quitada en Spotify | done | Se quita en YouTube tras confirmar |
| T.7 | Playlist colaborativa de Spotify | done | Con servicios falsos (mundo `collab`, GUI y CLI). Sin prueba real, por decisión del autor (2026-12-23): su cuenta no tiene ninguna |
| T.8 | Manual: mismo nombre sin marker | done | Con 2.1 |
| T.9 | Manual: sin búsquedas disponibles | done | Lo demás espera y no se quita nada |
| T.10 | Real: GUI en Windows | done | 2026-11-02, 11 videos escritos. Encontró la carrera de Desconectar, corregida con E2E |
| T.11 | Unit e integración de la GUI (Go) | done | `internal/{session,copier,report,update,consent,desktop}` |
| T.12 | E2E de la GUI | done | `gui/frontend/e2e`: cada prueba levanta su propia build con servicios falsos, en claro, oscuro y ventana mínima. En local y en CI (R.24) |
| T.13 | Empaque real | done | `.msi` en Windows 11 sin administrador; `.deb` en Debian 13 |
| T.14 | Real: GUI en Ubuntu 24.04 | done | 2026-11-14. Encontró P.1, P.2 y P.4 |
| T.15 | Real: GUI antes de `v0.2.0` (Ubuntu 24.04) | done | 2026-12-16: consentimiento, logins, copia, reportes y revocación |
| T.16 | Real: `.msi` de `v0.2.0` en Windows | done | 2026-12-16, por el autor, antes de publicar |
| T.17 | Real: configuración desde la app (P.3) y pulido, en Windows | done | 2026-12-23, por el autor: todo bien. La configuración ya se había probado en Ubuntu 24.04 (2026-12-21) |
| T.18 | Real: GUI después del pulido (Ubuntu 24.04) | done | 2026-12-23, ventana leída por AT-SPI con los nombres tapados (S.5). Una playlist nueva privada de 28 canciones, detenida en el video 10 y retomada: 27 videos, sin repetidos, y la tercera pasada al día. "Acoustics": 1 video cambiado (R.20). "Covers": la corrección del autor se queda. Detener una búsqueda, desconectar y cerrar, bien. 1,665 unidades y 57 búsquedas; 20 fueron de 69 canciones ya copiadas (I.15). Encontró I.20 |
| T.19 | Real: borrador de `v0.3.0` en Windows | done | 2026-12-23, por el autor, antes de publicar: el `.msi`, una copia real y Ctrl+C en una confirmación de `shell`. Todo bien. En esa copia Spotify aceptó las páginas de 100 canciones (R.30) |

### Prueba en Ubuntu (2026-11-14)

| ID | Item | Estado | Decisión |
|---|---|---|---|
| P.1 | AppArmor en el `.deb` de la GUI | done | Ubuntu 23.10+ bloquea el sandbox de WebKitGTK y la app no abría. El `.deb` instala un perfil que lo permite; se descartó apagar el sandbox |
| P.2 | Panel de opciones | done | Panel lateral que no bloquea: cuentas, idioma y archivo de configuración. Solo lleva marca la cuenta del servicio que ya está en pantalla. Acento cobalto (`#2955d3` / `#82a8fd`) y `.impeccable/config.json` en el repo, decisiones del autor |
| P.3 | Credenciales desde la app | done | La primera pantalla escribe el `.env` (0600, reemplazo atómico) con los valores pegados o con el JSON de Google. El secret importado nunca llega a la página. |
| P.4 | Validar la forma de las credenciales | done | Bloquea antes de abrir el navegador. El error nombra la variable y lo esperado, nunca el valor |
| P.5 | Abrir el `.env` y no su carpeta | done | Nautilus oculta los archivos con punto. En Windows se abre con el Bloc de notas |
| P.6 | Frontend de npm a pnpm | done | `minimumReleaseAge` va en `pnpm-workspace.yaml`: pnpm 12 ya no lo lee del `.npmrc` |
| P.7 | ~~Tipo de usuario "Personal" en Google~~ | done | Descartado por el autor (2026-12-23): ahorraba un paso de `docs/setup.md`, agregarse como tester, y pedía probarlo con un proyecto nuevo. La guía actual funciona |

### Revisión general (2026-12-10)

Se leyó todo el código, los workflows, el empaque y los documentos: 39 ítems.

| ID | Item | Estado | Decisión |
|---|---|---|---|
| R.1 | El paso 3 quedaba sin salida al desconectar YouTube | done | Regresa al paso 2 |
| R.2 | Lo mismo si `Copy.Write()` falla | done | Regresa al paso 2, con el error a la vista |
| R.3 | `Copy.Write` gastaba un plan incompleto | done | Se puede volver a buscar sin elegir otra vez |
| R.4 | Un video rechazado detenía la playlist | done | `404 videoNotFound` y `403 videoForbidden` se saltan y se reportan. Un error de la playlist, de la quota o de la sesión sí detiene |
| R.5 | `--lang` no traducía la ayuda | done | Se aplica antes de armar los comandos |
| R.6 | Textos fuera de i18n | done | |
| R.7 | Página del callback solo en inglés | done | |
| R.8 | Tablas de la CLI desalineadas con emojis | done | `table.go` mide el ancho visual, sin dependencias |
| R.9 | Señales y Ctrl+C en `shell` | done | Una señal revoca Google antes de salir, y las confirmaciones se pueden cancelar |
| R.10 | El CSV no llevaba BOM | done | Excel en Windows conserva los acentos |
| R.11 | El release usaba Go sin parches | done | `go 1.26.12` en los dos módulos; CI y release leen de ahí |
| R.12 | Sin análisis de vulnerabilidades en CI | done | `govulncheck` en los dos módulos. Sin `staticcheck` ni `golangci-lint` (decisión del autor) |
| R.13 | Nada actualizaba las dependencias fijadas | done | Dependabot semanal, con 7 días de espera. El digest de `debian:trixie` sigue a mano |
| R.14 | Alertas y protección de `main` apagadas | done | PR obligatorio, checks de CI y sin force-push |
| R.15 | Peticiones sin límite de tiempo | done | 30 s cada una |
| R.16 | Endurecimiento menor | done | El `code` sale de la URL del callback, los programas de Windows se abren por ruta completa y las respuestas tienen tope de 10 MiB |
| R.17 | Workflow de release | done | `-race`, validación del `.desktop` y attestation. Sin SBOM: los binarios de Go llevan su lista de módulos |
| R.18 | Sin reintentos | done | `internal/apihttp`: 3 intentos, respetando `Retry-After`. Nunca la quota diaria ni un POST que pudo haber funcionado: duplicaría un video |
| R.19 | Límites de nombre y descripción | done | Adoptar una playlist sin espacio para el marker se rechaza antes de escribir; el texto del usuario nunca se recorta |
| R.20 | Corrección manual detectada solo por título | done | 2026-12-23 (OK del autor): además del nombre de la canción en el título, el video debe nombrar a uno de sus artistas (título o canal) o durar lo mismo ±5 s. Antes, quitar "Hello Goodbye" y agregar "Hello" dejaba el video viejo. Consecuencia: una versión puesta a mano que no nombra al artista y dura distinto ahora sale entre los que se quitarán, a la vista antes de confirmar; con `-y` no hay pregunta. En las 11 playlists reales ya copiadas (97 canciones) cambió dos videos: un cover por el audio oficial, y un "Primer resultado" dudoso por otro igual de dudoso. El autor decidió dejar la regla así (2026-12-23) |
| R.21 | Videos repetidos en la playlist de YouTube | done | Se queda la primera copia y las demás se quitan tras confirmar. Al adoptar, esa vez no se tocan |
| R.22 | Reporte a medias si falla el disco | done | Se borra el archivo incompleto, que además bloqueaba reintentar |
| R.23 | Lint y pruebas del frontend | done | Oxlint y `node --test`, con job propio en CI (elección del autor) |
| R.24 | E2E en CI | done | 2026-12-23: Playwright directo en vez del kit privado `~/.e2e`, elección del autor; ahora cualquiera puede correrlos. Usan el Chrome instalado, sin descargar un navegador, y en CI tienen su propio job, sin GTK. Un puerto fijo por worker quitó una falla rara (1 de 99): otro proceso podía tomar antes el puerto libre que elegía cada prueba |
| R.25 | Cobertura baja | done | `session` 97 %, `copier` 92 %, `oauth` 82 %, `i18n` 100 % |
| R.26 | Presentación del repo público | done | `SECURITY.md`, `CONTRIBUTING.md`, código de conducta, plantillas, descripción y topics. *Private vulnerability reporting*, el canal que indica `SECURITY.md`, encendido el 2026-12-23 |
| R.27 | `typecheck` sin bindings generados | done | `wails3 task typecheck` los genera antes |
| R.28 | `useFlow` hacía demasiado | done | `flowState.ts` (transiciones puras, con pruebas), `flowActions.ts` y `flow.ts` (el hook) |
| R.29 | Detalles del frontend | done | Barras de progreso con nombre, sin `aria-live` por canción; copiar el enlace maneja el error |
| R.30 | Respuestas de Spotify más pesadas de lo necesario | done | 2026-12-23: páginas de 100 canciones, el máximo documentado, en vez de 50: la mitad de las llamadas en una playlist larga. `fields`, descartado por el autor: la documentación no dice que `next` conserve el filtro, y uno mal escrito haría ver canciones como no disponibles y propondría quitar sus videos. `market` no aporta: con el token de un usuario manda el país de su cuenta |
| R.31 | Dependencias atrasadas | done | Las sube Dependabot; Wails sigue fijo |
| R.32 | `i18n.T("\n")` | done | |
| R.33 | `docs/setup.md` desactualizado | done | |
| R.34 | `.env.example` dudaba del secret de Google | done | Es obligatorio. El texto vive también en `internal/config/example.go`; un test exige que coincidan |
| R.35 | Pregunta a Spotify sobre la vista de matches | done | Riesgo aceptado por el autor, sin preguntar (2026-12-23). Las vistas separadas evitan mezclar marcas, pero ninguna cláusula lo cubre de forma explícita (`docs/compliance.md`) |
| R.36 | `PRODUCT.md`: tres líneas *(inferred)* | done | Audiencia, voz y accesibilidad, confirmadas por el autor (2026-12-23) |
| R.37 | `PRIVACY.md`: lo que se lee, incompleto | done | |
| R.38 | Ícono sin uso | done | |

### Términos nuevos de Spotify (2026-12-12)

Correo de Spotify del 2026-12-10: Development Mode pasa a llamarse Personal tier. Cláusulas en `docs/compliance.md`.

| ID | Item | Estado | Decisión |
|---|---|---|---|
| S.1 | Playlists colaborativas de otro dueño | done | Se siguen copiando: riesgo aceptado por el autor. Si Spotify dice otra cosa, es un caso en `Playlist.AccessFor` |
| S.2 | Motivo falso al saltar playlists seguidas | done | El motivo es la política de Spotify, no la API |
| S.3 | Personal tier en los documentos | done | |
| S.4 | Acuerdo de usuario final (Terms V.11) | done | `TERMS.md` se acepta junto con `PRIVACY.md`, con una sola versión para los dos; un test exige que coincidan |
| S.5 | Herramientas de IA (Terms IV.4) | done | Fixtures con ID e ISRC inventados. A la IA no se le pegan datos reales |

### Releases

| ID | Item | Estado | Resultado |
|---|---|---|---|
| D.1 | Repo público | done | Sin credenciales reales en el historial (revisado antes de abrirlo) |
| D.2 | Release `v0.1.0` (CLI) | done | 2026-11-02 |
| D.3 | Release `v0.2.0` (GUI y CLI) | done | 2026-12-16, con attestation. El primer intento falló antes de crear nada; de ahí el ensayo `v0.0.0` en los PR que cambian `release.yml` |
| D.4 | Política de privacidad con URL pública | done | `PRIVACY.md` |
| D.5 | Release `v0.3.0` (configuración desde la app y quota del día) | done | 2026-12-23, publicado por el autor después de probar el borrador (T.19). Comprobado sin iniciar sesión: es el más reciente, los cinco archivos se descargan, las sumas coinciden y `v0.2.0` avisa de la actualización |

### Pruebas integrales (2026-12-21)

Siete rondas: gates, E2E de la GUI, la CLI como caja negra y la ventana real de Windows. Las cuatro primeras encontraron I.1–I.7; la 5 y la 6 pasaron completas; la 7 fue con cuentas reales (11 playlists, 45 videos escritos).

| ID | Item | Estado | Decisión |
|---|---|---|---|
| I.1 | Errores de uso de la CLI solo en inglés | done | Validadores propios en `usage.go` |
| I.2 | La CLI no se podía probar completa sin cuentas | done | Build `e2e` (nunca se publica) con el mismo `fakeapi.World` que la GUI |
| I.4 | La CLI salía con 1 y cortaba la revocación de Google | done | `signal.NotifyContext` cancela su contexto al detenerse y parecía SIGTERM. `main.go` lee un canal de señales |
| I.5 | Rutas con barras dobladas en Windows | done | |
| I.6 | Atribuciones en inglés con `--lang es` | done | La prueba de i18n solo ve literales dentro de `i18n.T`: nada de constantes |
| I.7 | El foco caía a `<body>` en cada paso | done | `Frame` lo lleva al título de la pantalla nueva (WCAG 2.4.3) |
| I.8 | Revisión independiente: CLI | done | Un comando mal escrito sale con 1 y una sugerencia |
| I.9 | Revisión independiente: GUI | done | El foco solo se mueve si el control enfocado desapareció |
| I.10 | Una búsqueda fallida perdía lo encontrado | done | Se puede escribir lo encontrado y el resto espera. Si la playlist no se puede leer, no se escribe (R.3) |
| I.11 | Valores mal formados sin explicación visible | done | |
| I.12 | Errores de YouTube en crudo en la GUI | done | `explain` en `internal/desktop/errors.go` |
| I.13 | Segunda revisión independiente | done | Al cerrar la consola de Windows hay unos 5 s: revoca al instante y espera hasta 2 s al comando |
| I.14 | 409 en el primer video de una playlist nueva | done | YouTube todavía la preparaba. Se reintenta, porque no cambió nada. El 2026-12-23, en una playlist nueva real, el primer video necesitó un segundo intento y la copia siguió: probablemente este caso (la app no guarda el motivo) |
| I.15 | Canciones ya copiadas que se buscaban otra vez | done | `match.Fold` ignora los acentos (elección del autor). Los demás casos siguen igual por decisión suya |
| I.16 | "Audio oficial del artista" en un canal ajeno | done | Si el Topic es de otro intérprete, dice "Audio oficial del álbum" |
| I.17 | Un `.env` con error de sintaxis mostraba su contenido | done | El error solo nombra el archivo |
| I.18 | Un E2E que dependía de la velocidad de la máquina | done | Los logins falsos terminan al instante; el mundo `waiting` no termina nunca |
| I.19 | Aviso de más al cancelar con Ctrl+C en `shell` | done | 2026-12-23: el prompt y el comando escuchan Ctrl+C solo en su turno. Antes, un vigilante aparte revisaba si había un comando corriendo, y a veces miraba cuando el cancelado ya había terminado: 6 de 60 cancelaciones en una terminal real, ahora 0 de 60 |
| I.20 | Detener no contaba el video que iba en camino | done | 2026-12-23, con cuentas reales: la app dijo 10 agregados y YouTube tenía 11, porque aplica la petición aunque se corte. Ahora se espera la respuesta de una escritura ya enviada (`apihttp.send`, hasta 30 s); vale para agregar, quitar y crear, en GUI y CLI |
| I.21 | La quota se contaba por sesión y no por día | done | 2026-12-23, a petición del autor: abrir la app otra vez el mismo día decía 0 de 100 búsquedas. Reemplaza a `planV2.md` §5 ("el contador vive en RAM"). `internal/quota` guarda la fecha del Pacífico y dos números, los comparten GUI y CLI, y se reinicia solo aunque la app siga abierta. Solo el login real toca ese archivo; pruebas y builds falsos no. `--max-searches` pasa a ser un límite del día. Un intento cuya conexión se cortó ya no cuenta: sin eso, un corte de red gastaría búsquedas que quizá nunca llegaron. No ve lo que gaste otro programa u otra computadora: ahí Google rechaza la búsqueda y la app lo dice. `PRIVACY.md` y `TERMS.md` suben a `2026-12-23`, así que se piden aceptar otra vez. Ese día, una sesión nueva del autor con cuentas reales siguió la cuenta desde 57 búsquedas hasta 74 |
| I.22 | El gasto del día no estaba a la vista | done | 2026-12-23, a petición del autor. Una franja sobre el pie, en todas las pantallas: búsquedas y unidades usadas, con su barra, y la hora local del reinicio. El panel de opciones termina donde ella empieza. La página lee `Copy.Quota` cada segundo durante un paso y cada 5 s en reposo, así que nota la CLI y la medianoche; es la única fuente de esas cifras, y se quitaron las copias del plan y del final. Avisa desde el 80 %. Si YouTube rechaza por quota, la cuenta del día pasa al tope, porque su palabra es la última (`countAsSpent`): sin eso la franja contradiría al aviso. La CLI se queda como estaba, por decisión del autor |
| I.23 | Botón de consentimiento tapado en la ventana mínima | done | 2026-12-23: lo encontró la primera corrida de los E2E en CI (R.24). Sin Segoe UI ni Noto Sans, un escritorio Linux puede caer en DejaVu Sans, más ancha: en español, a 900×640, "Acepto, continuar" quedaba cortado y había que desplazarse. En ventanas bajas la pantalla usa separaciones menores; en las demás no cambia. Los E2E lo cubren con las dos fuentes: DejaVu Sans en CI y Noto Sans en la laptop del autor |

## Log

| Fecha | Qué |
|---|---|
| 2026-12-23 | **`v0.3.0` publicado** (D.5), tras probarlo el autor en Windows (T.19): configuración desde la app, quota del día siempre a la vista y correcciones. |
| 2026-12-23 | Cierre de pendientes: Ctrl+C en `shell` (I.19), páginas de 100 canciones (R.30), E2E sin el kit y en CI (R.24), que encontraron I.23, *Private vulnerability reporting* (R.26) y la prueba del autor en Windows (T.17). Cerrados por decisión del autor: R.35, R.36, P.7 y T.7. |
| 2026-12-23 | Pulido general. **GUI:** transiciones entre pasos, filas que responden al cursor, barra de acción única y pantalla final con el resultado al frente; un error de quota se dice una vez y no por playlist. **Código:** `Review.tsx`, `runShell` y `runYouTubeCreate` divididos, sin cambio de comportamiento. **Regla:** R.20. **Pruebas:** tres E2E leían el estado sin esperar la llamada al backend y fallaban con la máquina ocupada; ahora esperan. **Cuentas reales:** T.18, que encontró I.20. **Quota:** la cuenta es del día, la recuerdan la app y la CLI (I.21) y la app la tiene siempre a la vista (I.22). **Documentos:** este archivo resumido y los README con la regla nueva. |
| 2026-12-21 | Siete rondas de prueba integral (I.1–I.18), la última con cuentas reales. Credenciales desde la app (P.3) y su validación (P.4), `govulncheck` (R.12), Dependabot (R.13), videos repetidos (R.21), lint y pruebas del frontend (R.23), `useFlow` dividido (R.28) y archivos del repo público (R.26). `PRIVACY.md` y `TERMS.md` suben a `2026-12-21`. |
| 2026-12-16 | **`v0.2.0` publicado**, el primero con la app de escritorio, tras probarlo en Windows y Ubuntu (T.15, T.16). Límites de tiempo, reintentos y attestation (R.15–R.18). `TERMS.md` nuevo (S.4). Términos de YouTube revisados otra vez: sin cambios obligatorios. |
| 2026-12-12 | Revisados los términos nuevos de Spotify: Soundsync sigue permitido (S.1–S.5). |
| 2026-12-10 | Revisión general (R.1–R.39). Cerrados el mismo día R.1–R.11, R.14 y R.32. |
| 2026-11-14 | GUI con cuentas reales en Ubuntu 24.04 (T.14). Perfil AppArmor, panel de opciones, acento cobalto y pnpm (P.1, P.2, P.5, P.6). El repo ya es público. |
| 2026-11-02 | **`v0.1.0` publicado** y fase 3 cerrada. Fase 4: GUI con Wails v3 sobre el motor de la CLI, `.msi` y `.deb`; prueba real en Windows (T.10). |
| 2026-11-01 | `planV2.md`. Fase 2 cerrada, con pruebas reales de adoptar, agregar y quitar. CI y workflow de release. |
| 2026-10-30 | Fase 1: logins, primera copia real y **GO** del autor. |
| 2026-10-26 | Fase 0: credenciales y revisión de los términos de Spotify y YouTube. |
| 2026-10-23 | `planV1.md` y este archivo. |
