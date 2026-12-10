# Arquitectura KeyFlow para Ubuntu Linux (X11 + Wayland)

Este documento define el diseño para portar **KeyFlow** a **Ubuntu Linux (22.04 / 24.04+)** manteniendo la misma experiencia de usuario que en Windows: menú rápido `..` con pestañas de categoría, expansión de triggers, macros (`{{date}}`, `{{time}}`, `{{clipboard}}`, `{{cursor}}`, `{{select}}`), Auto Complete y envío de imágenes + caption en WhatsApp Web / Desktop.

---

## 1. Reutilización vs. Capa Específica de OS

- **100% reutilizable sin cambios**:
  - `internal/config/`, `internal/expander/`, `internal/autocomplete/`, `internal/macro/`, `internal/storage/` (`modernc.org/sqlite` + respaldo `.zip`), y todo `frontend/` (React + TypeScript + Tailwind CSS).
- **Refactor necesario (`internal/platform/`)**:
  - Desacoplar `internal/app/app.go` de `internal/win32/` mediante interfaces Go con *build tags* (`//go:build windows` y `//go:build linux`).

```text
internal/
├── platform/
│   ├── platform.go          # Interfaces: InputHook, Injector, Popup, Tray, WindowProvider
│   ├── platform_windows.go  # Adaptador sobre internal/win32/
│   └── platform_linux.go    # Selector automático según XDG_SESSION_TYPE (x11 vs wayland)
└── linux/
    ├── x11/                 # XRecord + XTest + xclip + _NET_ACTIVE_WINDOW + AT-SPI2
    ├── wayland/             # evdev (/dev/input/event*) + /dev/uinput + wl-clipboard
    ├── popup_gtk.go         # Popup flotante GTK3 sin foco (GTK_WINDOW_POPUP / gtk-layer-shell)
    └── tray_sni.go          # StatusNotifierItem (libayatana-appindicator3)
```

---

## 2. Implementación por Servidor Gráfico en Ubuntu

| Subsistema | Ubuntu X11 | Ubuntu Wayland (por defecto) |
| :--- | :--- | :--- |
| **Captura global de teclado** | `XRecord` / `XInput2` | Lectura de `/dev/input/event*` (`evdev`) + `xkbcommon` para traducir layout/tildes |
| **Ventana y app activa** | `_NET_ACTIVE_WINDOW` + `_NET_WM_PID` (`/proc/<pid>/comm`) | D-Bus GNOME Shell / KDE KWin (con fallback XWayland para apps Electron) |
| **Posición del caret** | `AT-SPI2` (`org.a11y.atspi.Text`) | `AT-SPI2` (con fallback a zona inferior-central segura) |
| **Inyección de texto y borrado** | `XTest` (`BackSpace`, `Ctrl+V`) + `xclip` | `/dev/uinput` (`KEY_BACKSPACE`, `Ctrl+V`) + `wl-copy` |
| **Imágenes en WhatsApp Web** | `xclip -selection clipboard -t image/png` (o `text/uri-list`) + `Ctrl+V` | `wl-copy --type image/png` (o `text/uri-list`) + `Ctrl+V` vía `uinput` |
| **Popup flotante sin foco** | Ventana GTK3 `GTK_WINDOW_POPUP` | GTK3 + `gtk-layer-shell` (`LAYER_OVERLAY`, sin foco de teclado) |
| **Bandeja del sistema** | `libayatana-appindicator3` | `libayatana-appindicator3` (soporte nativo en Ubuntu Desktop) |
| **Inicio automático** | `~/.config/autostart/keyflow.desktop` | `~/.config/autostart/keyflow.desktop` |

---

## 3. Requisitos de Compilación y Empaquetado `.deb`

Dado que Wails en Linux enlaza con **GTK3** y **WebKit2GTK** mediante CGo, el binario Linux debe compilarse en un entorno **Ubuntu** (físico, VM, WSL2 Ubuntu o GitHub Actions `ubuntu-latest`):

```bash
# 1. Instalar dependencias de compilación en Ubuntu
sudo apt update
sudo apt install -y build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev \
  libayatana-appindicator3-dev libx11-dev libxtst-dev xclip wl-clipboard

# 2. Compilar binario Wails para Linux amd64
wails build -clean -platform linux/amd64
```

### Estructura del paquete `keyflow_1.0.0_amd64.deb`
- `DEBIAN/control`: dependencias de ejecución (`libgtk-3-0`, `libwebkit2gtk-4.1-0`, `libayatana-appindicator3-1`, `wl-clipboard`, `xclip`).
- `DEBIAN/postinst`: configura permisos para captura e inyección en Wayland sin ejecutar la app como root:
  ```bash
  echo 'KERNEL=="uinput", GROUP="input", MODE="0660"' > /etc/udev/rules.d/99-keyflow-uinput.rules
  udevadm control --reload-rules && udevadm trigger
  if [ -n "$SUDO_USER" ]; then usermod -aG input "$SUDO_USER"; fi
  ```
- `/usr/bin/keyflow`: ejecutable compilado.
- `/usr/share/applications/keyflow.desktop` + `/usr/share/icons/hicolor/512x512/apps/keyflow.png`: lanzador e ícono oficial.
