# KeyFlow — Especificación Técnica Clean-Room

> **Frontera Clean-Room**: Este documento resume exclusivamente la arquitectura funcional, máquina de estados, contratos Win32 y formatos de datos necesarios para construir **KeyFlow** desde cero en **Go**. No contiene código, recursos visuales, marcas ni lógica de licencias de terceros.

---

## 1. Hallazgos Arquitectónicos de Referencia (Inspección Estática PE con REA)

El análisis estático de un automatizador clásico de Windows (PE32 x86) confirma los pilares Win32 necesarios para que Text Expander y Auto Complete funcionen de manera confiable en cualquier aplicación de escritorio:

1. **Hook Global de Bajo Nivel (`WH_KEYBOARD_LL`)**:
   - Registrado con `SetWindowsHookExW` en un hilo dedicado con bucle de mensajes (`GetMessageW` / `DispatchMessageW`).
   - Filtrado obligatorio de eventos inyectados (`LLKHF_INJECTED`, `LLKHF_LOWER_IL_INJECTED`) para evitar bucles de retroalimentación al simular pulsaciones.
   - Resolución de carácter dependiente del layout del hilo en primer plano (`GetForegroundWindow` -> `GetWindowThreadProcessId` -> `GetKeyboardLayout` -> `ToUnicodeEx`), cuidando las *dead keys* (tildes y diacríticos) para no alterar el estado interno del teclado de la ventana destino.

2. **Contexto de Ventana y Filtro por Proceso**:
   - Identificación de la ventana activa (`GetForegroundWindow`, `GetWindowTextW`, `OpenProcess` + `QueryFullProcessImageNameW` / `GetModuleBaseNameW`) para permitir listas de exclusión (`deny`) o inclusión (`allow`) por ejecutable (`.exe`).

3. **Detección de Caret (Posición del Cursor de Texto)**:
   - Combinación de `GetGUIThreadInfo` (para controles Win32 clásicos) y COM / Windows UI Automation (`ole32.dll` -> `IUIAutomation` `TextPattern` / `TextPattern2`) para editores modernos (Chromium, Electron, VS Code, Office), con respaldo seguro basado en puntero/ventana cuando una app no expone coordenadas de caret.

4. **Estrategia Híbrida de Inyección de Texto**:
   - **Texto corto**: `SendInput` con `KEYEVENTF_UNICODE` (soporte completo de Unicode/UTF-16, tildes, `ñ` y símbolos).
   - **Texto largo o multilínea**: *Clipboard Swap* atómico (`OpenClipboard`, respaldo de `CF_UNICODETEXT`, escritura de expansión, envío de `Ctrl+V`, pausa breve configurable y restauración del portapapeles original).

5. **Popup Flotante Sin Robo de Foco**:
   - Ventana Win32 `WS_POPUP` con estilos extendidos `WS_EX_NOACTIVATE | WS_EX_TOPMOST | WS_EX_TOOLWINDOW`, renderizado GDI nativo y reposicionamiento limitado al área de trabajo del monitor (`MonitorFromPoint` + `GetMonitorInfoW`).

6. **Bandeja del Sistema (`Shell_NotifyIconW`) + Instancia Única**:
   - Servicio persistente en bandeja con menú contextual (`CreatePopupMenu`, `TrackPopupMenuEx`) y mutex con nombre para evitar múltiples hooks simultáneos.

---

## 2. Especificación Funcional de KeyFlow

### 2.1 Text Expander

- **Modos de Disparo**:
  - `separator`: dispara cuando el usuario escribe un trigger completo seguido de un carácter separador configurable (por defecto: espacio, tab, enter o signos `-()[]{}:;'"/\,.?!`). Puede conservar o consumir el separador según preferencia global o por snippet.
  - `immediate`: dispara inmediatamente al completarse la última letra del trigger.
- **Gestión del Buffer de Escritura**:
  - Buffer circular acotado (128 runas).
  - `Backspace` elimina la última runa del buffer.
  - Eventos que resetean el buffer: cambio de ventana activa, clic del ratón (`WM_LBUTTONDOWN` / `WM_RBUTTONDOWN`), teclas de navegación (`Left`, `Right`, `Up`, `Down`, `Home`, `End`, `PgUp`, `PgDn`), `Escape`, o combinaciones con `Ctrl` / `Alt` / `Win`.
- **Smart-Case (`case_mode`)**:
  - `smart`: si el usuario escribió todo en minúsculas -> expansión tal cual; si escribió la primera en mayúscula -> capitaliza la primera letra de la expansión; si escribió todo en mayúsculas (longitud ≥ 2) -> expansión en mayúsculas.
  - `exact`: coincidencia exacta sensible a mayúsculas/minúsculas.
  - `insensitive`: coincidencia insensible manteniendo el texto de la expansión intacto.
- **Filtro por Aplicación**:
  - `all`: activo en cualquier ventana.
  - `allow`: solo activo si el `.exe` actual coincide con la lista.
  - `deny`: inactivo si el `.exe` actual coincide con la lista.
- **Macros Dinámicas (Sintaxis KeyFlow `{{...}}`)**:
  - `{{date}}` o `{{date:YYYY-MM-DD}}` / `{{date:DD/MM/YYYY}}` (fecha local actual).
  - `{{time}}` o `{{time:HH:mm}}` / `{{time:HH:mm:ss}}` (hora local actual).
  - `{{clipboard}}`: texto plano actual del portapapeles.
  - `{{cursor}}`: marca la posición final deseada del cursor; el motor calcula el desplazamiento desde el final del texto insertado y envía `VK_LEFT` tras la inserción.
  - `{{select:Opción A|Opción B|Opción C}}`: muestra el popup nativo de selección múltiple (o si un snippet tiene variantes asociadas) y solo inyecta la opción elegida.

### 2.2 Auto Complete

- **Activación**:
  - Se evalúa la palabra actual que el usuario está escribiendo (runas alfabéticas/letras desde el último separador).
  - Cuando `len(prefix) >= minPrefixLength` (por defecto `3`), consulta el **Trie en memoria** buscando hasta `maxSuggestions` (por defecto `8`).
- **Ranking y Coincidencias**:
  - Búsqueda de prefijo insensible a mayúsculas (con normalización opcional de tildes para español).
  - Puntuación ordenada por: `learned_frequency * 10 + base_frequency` y prioridad del diccionario.
  - Adaptación de capitalización (`CorrectCase`): si el prefijo empieza en mayúscula (o todo mayúscula), adapta la sugerencia al mismo patrón.
- **Interacción con el Popup Flotante**:
  - Aparece bajo el caret (o sobre él si no cabe debajo en el monitor), sin robar el foco.
  - Navegación cuando el popup está visible: `ArrowDown`, `ArrowUp`, `Escape` (cierra), `Tab` / `Enter` (acepta la sugerencia seleccionada; opcionalmente `1..9` si `acceptWithNumbers` está activo).
  - Al aceptar: borra las `len(prefix)` letras escritas con `VK_BACK` e inyecta la palabra completa (más un espacio opcional si `appendSpace` está activado).
- **Motor de Aprendizaje**:
  - Cuando se completa una palabra al pulsar separador (si `learnEnabled` está activo):
    - Solo aprende palabras que cumplan: `len >= learnMinLength` (por defecto `5`), compuestas únicamente por letras Unicode (excluye automáticamente códigos, números y posibles contraseñas con símbolos/dígitos).
    - Tras `learnThreshold` repeticiones (por defecto `3`) o incremento progresivo, queda disponible en el Trie de sugerencias y puede consultarse/eliminarse desde la UI.

### 2.3 Persistencia y Migración

- **Base de datos SQLite** (`modernc.org/sqlite`, `CGO_ENABLED=0`, modo WAL) ubicada en `%APPDATA%\KeyFlow\keyflow.db` (o junto al ejecutable si se pasa `--portable`).
- **Exportación / Importación JSON**: respaldo completo de snippets, diccionarios, palabras aprendidas y ajustes.
- **Importador Opcional de Solo Lectura (`.txt` / `.fkp`)**:
  - `.txt`: una palabra por línea (opcionalmente `palabra<tab>frecuencia`) -> diccionario de Auto Complete.
  - `.fkp`: líneas `::<trigger>::<texto>` o `:*:<trigger>::<texto>` -> convierte `` `n `` a `\n` y `{Left N}` a marcador equivalente de cursor en un snippet limpio de KeyFlow.
