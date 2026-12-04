# Hiedra

Cliente visual de git para repositorios locales, al estilo de GitKraken: grafo de
ramas, staging por trozos, merge y rebase con editor de conflictos, remotos,
stash, tags y configuración de git, todo desde una ventana.

Su rasgo principal es la **transparencia**: cada clic ejecuta comandos `git`
reales y la app te los enseña. Una consola muestra el comando exacto (listo para
copiar y pegar en la terminal) con su salida, y toda operación destructiva o que
habla con un servidor remoto te muestra antes lo que va a ejecutar y te pide
confirmación.

Hecho con Go + [Wails v2](https://wails.io) y Svelte 5 + TypeScript. Usa el
`git` instalado en tu sistema, así que respeta tu configuración, tus hooks y tus
credenciales.

![Grafo de commits](docs/screenshots/grafo.png)

## Contenido

- [Funcionalidades](#funcionalidades)
- [Instalación](#instalación)
- [Uso](#uso)
- [Atajos de teclado](#atajos-de-teclado)
- [Dónde guarda sus datos](#dónde-guarda-sus-datos)
- [Desarrollo](#desarrollo)

## Funcionalidades

### Historial

- **Grafo de commits** con carriles de colores, curvas en bifurcaciones y merges,
  y etiquetas de ramas locales, remotas y tags. La rama actual va marcada y, si
  una rama local coincide con su remota, se muestran juntas (☁).
- **Detalle de commit**: mensaje completo, autor, fecha, SHA (copiable), padres
  (navegables), ficheros cambiados y su diff.
- **Diff unificado o lado a lado**, con números de línea.
- **Colores de sintaxis** en diffs, ficheros y el editor de conflictos (PHP, Go,
  JS/TS, JSX/TSX, Vue, HTML, CSS/SCSS/Less, C#, Java, Python, JSON, YAML, XML,
  SQL, Markdown, shell, Dockerfile y Makefile), con la paleta de Hiedra en tema
  claro y oscuro.
- **Búsqueda** (Ctrl+F) por mensaje, autor, hash o nombre de rama/tag. Resalta
  las coincidencias, atenúa el resto y salta entre ellas sin romper el grafo.
- **Ocultar ramas remotas** del grafo.
- **Refresco automático**: si haces commit, checkout o editas ficheros desde la
  terminal o tu editor, la vista se actualiza sola.

### Historial de un fichero

![Historial de un fichero](docs/screenshots/historial-fichero.png)

El equivalente a `git log -p --follow -- <fichero>`, en la vista **Historial de
ficheros** (selector junto a la rama, en la cabecera):

- **Árbol de ficheros** de la rama, remota, tag o commit que elijas, con filtro
  por nombre.
- **Commits que tocan el fichero**, siguiendo los renombrados: los anteriores al
  cambio de nombre también aparecen, con el nombre antiguo indicado.
- **Qué le hizo cada commit**: mensaje, autor, fecha y SHA, y debajo el diff de
  ese fichero (unificado o lado a lado) o el **fichero completo** tal como quedó
  en ese commit.
- Se abre también con clic derecho → *Ver historial del fichero* desde el detalle
  de un commit o desde los cambios sin commitear, o con el botón *Historial* sobre
  el diff. *Ver en el grafo* (o doble clic en el commit) te lleva de vuelta.

### Cambios sin commitear

![Panel de cambios](docs/screenshots/working-tree.png)

- **Fila `// WIP`** encima de HEAD con el número de ficheros cambiados.
- Listas **Sin stage** y **En stage**. Stage y unstage por fichero, de todo, o
  **por trozo** desde el propio diff.
- **Descartar** cambios de un fichero o de un trozo, con confirmación.
- **Caja de commit**: resumen (avisa a partir de 72 caracteres), descripción,
  **amend** del último commit, «stage de todo y commit» y Ctrl+Enter para enviar.
  El borrador se conserva aunque navegues por otros commits.
- **Stash** de los cambios, con mensaje e incluyendo opcionalmente los ficheros
  nuevos.

### Ramas, merge y rebase

- **Panel lateral** con las ramas locales (agrupadas por carpeta, con ↑↓ respecto
  a su remota), los tags y los stashes. Clic: salta al commit. Doble clic:
  checkout (en un stash: aplicarlo).
- **Menú contextual** (clic derecho) en commits y ramas:
  checkout (de una rama, de un commit suelto o de una rama remota como rama
  local), crear / renombrar / borrar rama, **merge** en la rama actual,
  **rebase** de la actual sobre otra, **cherry-pick**, **revert**, **reset**
  (soft, mixed o hard, con explicación), crear tag y copiar SHA.
- Cuando un merge, rebase, cherry-pick o revert se para por conflictos, aparece
  un **banner** con *Abortar* y *Continuar*.
- **Editor de conflictos de tres paneles** (estilo PhpStorm): *nuestro* |
  *resultado editable* | *suyo*, alineados por bloques. En cada conflicto puedes
  aceptar un lado, los dos o editar a mano; los cambios que no chocan ya vienen
  integrados.

![Editor de conflictos](docs/screenshots/conflictos.png)

### Remotos

- **Fetch**, **Pull** y **Push** desde la cabecera, con los commits por
  delante y por detrás y la hora del último fetch.
- Pull **solo fast-forward** por defecto. Si las ramas han divergido, te ofrece
  rebase o merge explicando cada uno.
- **Publicar** una rama nueva (`git push -u`) eligiendo el remoto.
- **Push de tags**.
- **Toda acción remota pide confirmación** y muestra el comando exacto.
- Si falla la autenticación, explica cómo configurar las credenciales.

### Varios repositorios

- **Pestañas**, una por repositorio, que se restauran al volver a abrir la app.
- **Repositorios recientes** en la pantalla de inicio y en el botón «+».

### Configuración de git

![Configuración](docs/screenshots/configuracion.png)

Con el botón ⚙ de la cabecera puedes editar la configuración **global** y la
**del repositorio** lado a lado, viendo cuál se aplica, con una explicación en
cada campo:

- Identidad: `user.name`, `user.email`.
- Remotos del repositorio: añadir, renombrar, quitar, cambiar la URL y convertir
  entre HTTPS y SSH.
- Credenciales y editor: `credential.helper`, `core.editor`, `core.autocrlf`.
- Tabla avanzada con **todas** las claves, su ámbito y su origen.

Los cambios no se aplican hasta pulsar **Guardar**, que muestra los comandos
`git config` / `git remote` que se van a ejecutar.

### Consola de comandos

Panel inferior con todos los comandos git que ejecuta la app: el comando exacto,
si fue bien o mal, cuánto tardó y su salida (clic para desplegar). Por defecto
muestra los que modifican el repositorio; con la casilla **Lecturas** también
ves las consultas (`log`, `show`, `diff`…).

## Instalación

Las versiones compiladas están en la sección **Releases** del repositorio.

### Linux / WSL2

Requisitos: `git`, GTK 3 y WebKitGTK 4.1. En Debian/Ubuntu:

```sh
sudo apt install git libgtk-3-0 libwebkit2gtk-4.1-0
```

Instalación:

```sh
chmod +x hiedra-linux-amd64
mv hiedra-linux-amd64 ~/.local/bin/hiedra    # o cualquier carpeta de tu PATH
```

En **WSL2** la ventana se muestra en Windows gracias a WSLg (Windows 10 21H2+ u
11). Usa esta versión para los repositorios que tengas **dentro** de WSL
(`~/projects/...`): es mucho más rápida que acceder a ellos desde Windows.

> Si en la terminal ves `libEGL warning: ... Permission denied`, añade tu usuario
> al grupo `render` (`sudo usermod -aG render $USER`) y reinicia WSL
> (`wsl --shutdown`) para que WebKit use la GPU. Son avisos inofensivos.

### Windows

Requisitos:

- [Git for Windows](https://git-scm.com/download/win), que incluye el gestor de
  credenciales.
- WebView2, que ya viene con Windows 10 y 11.

Descarga `hiedra-windows-amd64.exe` y ejecútalo. Como el ejecutable no está
firmado, SmartScreen puede avisar la primera vez («Más información» →
«Ejecutar de todas formas»).

Usa esta versión para los repositorios que estén en el disco de Windows
(`C:\...`). Para repositorios dentro de WSL, mejor la versión de Linux.

### macOS

Requisitos: `git`. El de Apple viene con las Command Line Tools
(`xcode-select --install`) e incluye el gestor de credenciales del llavero
(`osxkeychain`). El de Homebrew también sirve. No hace falta nada más: la
ventana usa el WebKit del sistema. Funciona en Intel y Apple Silicon (macOS
10.13+).

Descarga `hiedra-macos-universal.zip`, descomprímelo y mueve `hiedra.app` a
*Aplicaciones* (puedes renombrarla a `Hiedra.app`). Como la app no está
firmada, la primera vez macOS dirá que no puede abrirla o que «está dañada».
Quítale la cuarentena:

```sh
xattr -dr com.apple.quarantine /Applications/Hiedra.app
```

o haz clic derecho en la app → *Abrir* → *Abrir*.

Para lanzarla desde la terminal como en Linux, enlaza el ejecutable que va
dentro de la app en una carpeta de tu PATH:

```sh
ln -s /Applications/Hiedra.app/Contents/MacOS/hiedra /usr/local/bin/hiedra
# en Apple Silicon con Homebrew también vale /opt/homebrew/bin/hiedra
```

### Actualizaciones

Hiedra comprueba al arrancar, y luego cada 6 horas, si hay una versión nueva en
GitLab. Si la hay, aparece **Nueva versión X.Y.Z** en la barra de pestañas. Al
pulsarlo ves las novedades, qué se va a descargar y qué fichero se reemplaza;
con **Actualizar y reiniciar** la descarga, la verifica con `SHA256SUMS`, sustituye
la instalación y se vuelve a abrir con tus pestañas. También puedes buscar
actualizaciones a mano en *Acerca de* (ⓘ).

- **Linux / WSL2**: se reemplaza el binario (por ejemplo `~/.local/bin/hiedra`).
  Si está en una carpeta donde tu usuario no puede escribir, como
  `/usr/local/bin`, el botón abre la página de descarga.
- **Windows**: el `.exe` en uso se renombra a `.exe.old` y se borra en el
  siguiente arranque.
- **macOS**: se sustituye `Hiedra.app`. Mientras las versiones no incluyan el
  `.zip` de macOS, verás el aviso con un enlace a la página de descarga.

## Uso

```sh
hiedra                 # abre el repo de la carpeta actual (o tus pestañas guardadas)
hiedra ~/projects/foo  # abre ese repo (en una pestaña nueva si ya tenías otras)
hiedra -f .            # se queda enganchado a la terminal y muestra los logs
```

En Linux y macOS, Hiedra se separa de la terminal al arrancar (como `code .`) y
te devuelve el prompt. Sus mensajes van al log (ver
[Dónde guarda sus datos](#dónde-guarda-sus-datos)). Si la abres desde el Dock o
el Finder en vez de la terminal, recupera tus pestañas guardadas.

### Flujos habituales

| Quiero… | Cómo |
|---|---|
| Hacer un commit | Selecciona la fila `// WIP`, haz *Stage* de los ficheros o de los trozos que quieras, escribe el resumen y pulsa Ctrl+Enter. |
| Subir solo parte de un fichero | En el diff de la fila WIP, pulsa *Stage trozo* en el trozo que quieras. |
| Cambiar de rama | Doble clic en la rama del panel lateral. |
| Crear una rama | Clic derecho en un commit o una rama → *Crear rama aquí…*. |
| Integrar una rama | Clic derecho en ella → *Merge X en main*. Si hay conflictos, *Resolver…* en cada fichero y luego *Continuar*. |
| Traer cambios del servidor | *Fetch* para ver qué hay, *Pull* para integrarlo. |
| Subir mis commits | *Push* (o *Publicar* si la rama es nueva). |
| Guardar cambios para después | Botón *Stash* junto a la caja de commit; recupéralos con doble clic en el stash. |
| Deshacer un commit ya subido | Clic derecho → *Revert* (crea un commit que lo deshace). |
| Deshacer commits locales | Clic derecho en el commit destino → *Reset de main a este commit…* y elige soft, mixed o hard. |
| Ver cómo ha cambiado un fichero | *Historial de ficheros* en la cabecera → elige el fichero en el árbol y luego un commit. O clic derecho en el fichero → *Ver historial del fichero*. |
| Ver qué ha hecho la app | Despliega la consola inferior; activa *Lecturas* para verlo todo. |

## Atajos de teclado

| Atajo | Acción |
|---|---|
| ↑ / ↓, RePág / AvPág | Moverse por el grafo |
| ↑ / ↓ | Moverse por los commits de un fichero (en *Historial de ficheros*) |
| Ctrl+F | Buscar en el historial |
| Enter / Shift+Enter | Siguiente / anterior resultado |
| Esc | Cerrar la búsqueda, el menú o el diálogo |
| Ctrl+Enter | Hacer commit (en la caja de commit) |
| Ctrl+Tab / Ctrl+Shift+Tab | Pestaña siguiente / anterior |
| Clic central en una pestaña | Cerrarla |

En macOS, Cmd+F y Cmd+Enter funcionan igual que Ctrl+F y Ctrl+Enter. Para
cambiar de pestaña se usa Ctrl+Tab, como en el navegador.

## Dónde guarda sus datos

| Qué | Dónde |
|---|---|
| Pestañas abiertas y recientes | Linux: `~/.config/hiedra/state.json`<br>macOS: `~/Library/Application Support/hiedra/state.json`<br>Windows: `%AppData%\hiedra\state.json` |
| Log de la app | Linux: `~/.cache/hiedra/hiedra.log`<br>macOS: `~/Library/Caches/hiedra/hiedra.log` |
| Tamaños de paneles, modo de diff, filtros, tema | Almacenamiento local de la ventana |

La app se llamaba Kraken: al arrancar por primera vez como Hiedra recupera las
pestañas y recientes de la carpeta `kraken` equivalente si existe.

Hiedra no guarda contraseñas ni tokens: usa el gestor de credenciales de git.

## Desarrollo

Requisitos: Go 1.25+, Node 20+ y el CLI de Wails. Además, en Linux,
`build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`, y en macOS, las
Command Line Tools de Xcode (`xcode-select --install`).

### Compilar en Linux / WSL2 paso a paso

Probado en Ubuntu 26.04 bajo WSL2. En un Linux nativo los pasos son los
mismos, saltándote el primero.

**1. WSL2 con WSLg.** Desde PowerShell en Windows, actualiza WSL para tener
WSLg (lo que muestra las ventanas de Linux en el escritorio de Windows):

```powershell
wsl --update
wsl --shutdown
wsl --version     # debe aparecer una línea «Versión de WSLg»
```

**2. Dependencias del sistema** (compilador de C, cabeceras de GTK y WebKit, y
git):

```sh
sudo apt update
sudo apt install -y build-essential pkg-config git curl \
  libgtk-3-dev libwebkit2gtk-4.1-dev
```

**3. Go 1.25 o superior.** El paquete `golang-go` de algunas versiones de
Ubuntu se queda corto; lo más fiable es el tarball oficial (mira la última
versión en <https://go.dev/dl/>):

```sh
curl -LO https://go.dev/dl/go1.25.5.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.25.5.linux-amd64.tar.gz
rm go1.25.5.linux-amd64.tar.gz
```

Añade Go y la carpeta donde `go install` deja los binarios a tu PATH, en
`~/.bashrc` o `~/.zshrc`:

```sh
export PATH="$PATH:/usr/local/go/bin:$HOME/go/bin"
```

Abre una terminal nueva (o `source ~/.zshrc`) y comprueba con `go version`.

**4. Node 20 o superior.** Con [nvm](https://github.com/nvm-sh/nvm):

```sh
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.3/install.sh | bash
# abre una terminal nueva
nvm install --lts
node -v    # v20 o superior
```

Si tu Ubuntu trae ya Node 20+ (`apt-cache policy nodejs`), también vale
`sudo apt install -y nodejs npm`.

**5. CLI de Wails** (v2, la misma versión que usa `go.mod`):

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.0
wails doctor
```

`wails doctor` debe listar GTK, WebKit (`libwebkit2gtk-4.1-dev`), gcc, pkg-config
y npm como instalados. Si dice que falta `libwebkit2gtk-4.0-dev`, ignóralo:
Hiedra usa la 4.1 mediante la etiqueta `webkit2_41`.

**6. Clonar el repositorio** dentro del sistema de ficheros de WSL (en `~`, no en
`/mnt/c/...`, que es mucho más lento):

```sh
mkdir -p ~/projects && cd ~/projects
git clone https://gitlab.com/jpuchades.dev/hiedra.git
cd hiedra
```

**7. Compilar.** `wails build` instala las dependencias del frontend
(`npm install`), lo compila y lo empaqueta dentro del binario de Go:

```sh
wails build -clean -tags webkit2_41 -platform linux/amd64 -trimpath -ldflags "-s -w"
```

El resultado es un único ejecutable en `build/bin/hiedra`. Pruébalo con
`./build/bin/hiedra -f .`

**8. Instalar** en una carpeta de tu PATH:

```sh
mkdir -p ~/.local/bin
cp build/bin/hiedra ~/.local/bin/hiedra
hiedra ~/projects/algun-repo
```

En Ubuntu `~/.local/bin` entra en el PATH al abrir una sesión nueva si la carpeta
existe; si no, añádelo como en el paso 3.

**Problemas frecuentes**

- `wails: command not found` o `go: command not found`: falta el `export PATH`
  del paso 3, o no has abierto una terminal nueva.
- `Package webkit2gtk-4.0 was not found`: te has dejado `-tags webkit2_41` en
  `wails build` / `wails dev`.
- `Package gtk+-3.0 was not found` o `gcc: not found`: falta el paso 2.
- No aparece ninguna ventana o sale `cannot open display`: WSLg no está activo;
  repite el paso 1 y comprueba que `echo $DISPLAY $WAYLAND_DISPLAY` no está
  vacío.
- Avisos `libEGL warning`: ver la nota de *Instalación → Linux / WSL2*.

### Otras tareas

```sh
# desarrollo con recarga en caliente (también en http://localhost:34115)
WAILS_DEV_ALLOWED_HOSTS=wails.localhost \
  wails dev -tags webkit2_41 -appargs ~/projects/algun-repo

go test ./internal/...      # tests (crean repos temporales; no tocan tu ~/.gitconfig)
go generate ./...           # tras añadir o cambiar métodos exportados de Session

# versiones de distribución
wails build -clean -tags webkit2_41 -platform linux/amd64 -trimpath -ldflags "-s -w"
wails build -platform windows/amd64 -trimpath -ldflags "-s -w" -o hiedra.exe
```

La versión de macOS **solo se puede compilar en un Mac** (Wails no hace
compilación cruzada a macOS):

```sh
wails build -clean -platform darwin/universal -trimpath -ldflags "-s -w"
# genera build/bin/hiedra.app (Intel + Apple Silicon); para la release:
ditto -c -k --keepParent build/bin/hiedra.app hiedra-macos-universal.zip
```

Para usarla en tu propio Mac basta con copiar `build/bin/hiedra.app` a
`/Applications`. Al haberla compilado tú, macOS no le pone cuarentena.

### Publicar una versión

Cada versión publicada en GitLab es lo que las apps instaladas ofrecen como
actualización. Desde la raíz del repo, en `main` y sin cambios pendientes:

```sh
export GITLAB_TOKEN=glpat-…            # token personal con permiso «api»
go run ./internal/release 2.1.0         # o -dry-run para probar sin publicar
```

El comando:

1. Comprueba que la versión es mayor que la de `wails.json` y que `main` está al
   día con `origin`.
2. Sube la versión en `wails.json`, hace el commit «Release v2.1.0» y crea el tag.
3. Compila Linux y Windows en `dist/v2.1.0/` y genera `SHA256SUMS`.
4. Te enseña los ficheros y las notas (los asuntos de los commits desde la
   versión anterior; usa `-notes fichero.md` para escribirlas tú) y pregunta
   **¿Publicar?**. Si contestas que no, deshace el commit y el tag.
5. Sube los ficheros al registro de paquetes de GitLab, hace `git push origin
   main v2.1.0` y crea la release con los ficheros enlazados.

Para incluir macOS, compila el `.zip` en un Mac (ver arriba) y añádelo con
`-mac hiedra-macos-universal.zip`.

Para probar una actualización de punta a punta sin publicar, sirve
`dist/vX.Y.Z/` junto a un `latest.json` con el formato de la API de releases de
GitLab y arranca Hiedra con `HIEDRA_UPDATE_API=http://localhost:8765/latest.json`.
Con esa variable también se puede actualizar una versión de `wails dev`.

### Estructura

| Ruta | Contenido |
|---|---|
| `main.go`, `app.go` | Arranque, pestañas, recientes y estado persistido |
| `session*.go` | Un repositorio abierto: todo lo que la interfaz puede hacer con él |
| `app_bind_gen.go` | Generado por `internal/genbind`: envoltorios con el id de pestaña para Wails |
| `internal/git` | Capa sobre el CLI de git: lectura, comandos de escritura y registro de cada ejecución |
| `internal/graph` | Cálculo de carriles del grafo (puro y con tests) |
| `internal/watch` | Vigilancia de `.git` y del working tree con fsnotify |
| `internal/update`, `update.go` | Buscar versiones nuevas en GitLab, verificarlas e instalarlas |
| `internal/release` | Comando para publicar una versión (compilar, subir, crear la release) |
| `frontend/src` | Interfaz en Svelte 5: grafo, paneles, diálogos, consola, configuración |

Cada comando git es un valor `git.Cmd` que se puede **mostrar antes de
ejecutarlo**. Así es como los diálogos de confirmación enseñan exactamente lo que
va a pasar.
