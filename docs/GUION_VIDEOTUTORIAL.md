# Guion Completo de Videotutorial — KeyFlow v1.0.0

- **Duración estimada:** 5:30 – 6:30 minutos
- **Formato:** YouTube / Facebook (16:9, 1080p)
- **Caso práctico:** Tienda de cuentas Streaming (*StreamPlus*: Netflix, Disney+, Max, Prime Video) atendiendo clientes por WhatsApp.

---

## 1. Checklist Pre-Grabación (5 minutos antes de pulsar REC)

- [ ] **Resolución y escala:** Pantalla a `1920×1080` con escala de Windows al **125% o 150%** para que el menú flotante `..` y el texto se lean bien incluso desde celulares.
- [ ] **Chat de prueba limpio:** Abre **WhatsApp Web** o **WhatsApp Desktop** en un chat contigo mismo (o un número de prueba) para no exponer números ni mensajes privados.
- [ ] **Material de demo listo en el Escritorio:**
  1. Una imagen de promoción (ej. `promo-streaming.png`).
  2. Un Bloc de notas o Excel abierto con una línea ficticia lista para copiar: `cliente.demo@streamplus.com | Clave2026`.
- [ ] **Base limpia en KeyFlow (opcional para grabar el flujo real):** Si quieres mostrar cómo se carga el pack desde cero, asegúrate de saber dónde está la pestaña **Guía y Tutorial → Cargar pack Streaming**.
- [ ] **OBS / Grabador:** Audio del micrófono probado (sin eco) y ocultar marcadores personales del navegador.

---

## 2. Guion Detallado (Voz + Pantalla)

### Bloque 1 — Gancho / Hook (`0:00 – 0:30`)

| En Pantalla | Voz / Teleprompter |
| :--- | :--- |
| **Escena:** WhatsApp Web abierto. Escribes `..promo`, pulsas `Enter`, aparece la imagen promocional con texto formateado al instante. | *"¿Vendes por WhatsApp y pierdes horas escribiendo o copiando y pegando los mismos mensajes, precios e imágenes todos los días? Mira esto: escribo dos puntos, elijo mi promo y en dos segundos tengo imagen y texto listos para enviar. Hoy te presento **KeyFlow**, una herramienta gratuita para Windows que te permite tener respuestas rápidas estilo WhatsApp con imágenes, variables automáticas y mucho más. ¡Vamos a ver cómo se usa!"* |

---

### Bloque 2 — Descarga, Instalación y Tema (`0:30 – 1:10`)

| En Pantalla | Voz / Teleprompter |
| :--- | :--- |
| Abrir el enlace del Release `v1.0.0` en GitHub. Señalar `KeyFlow-Setup-Windows-amd64.exe` y `KeyFlow-Portable-Windows-amd64.exe`. | *"Para descargarlo, entra al enlace que te dejo en la descripción. Tienes el instalador clásico `KeyFlow-Setup-Windows-amd64.exe` y también una versión portable. Descargamos el instalador y lo ejecutamos."* |
| Aparece la ventana azul de **Windows SmartScreen**. Hacer clic en **Más información** -> **Ejecutar de todas formas**. | *"Un detalle importante: como es una herramienta independiente recién publicada, Windows puede mostrar este aviso de SmartScreen. Solo haz clic en **Más información** y luego en **Ejecutar de todas formas**. La instalación toma diez segundos."* |
| Se abre KeyFlow mostrando la **intro animada**. Clic en el **switch Sol/Luna** arriba a la izquierda para mostrar modo Claro y Oscuro. | *"Al abrirse verás la pantalla de bienvenida y llegarás directo a la pestaña principal de **WhatsApp**. Arriba a la izquierda tienes el interruptor para cambiar entre modo **Oscuro** y modo **Claro** según tu preferencia."* |

---

### Bloque 3 — Crear tu Primera Plantilla de WhatsApp (`1:10 – 2:30`)

| En Pantalla | Voz / Teleprompter |
| :--- | :--- |
| Clic en **+ Nueva plantilla WhatsApp**. Escribir Trigger: `oferta`, Categoría: `Streaming`, Descripción: `Combo 3x1 con imagen`. | *"Vamos a crear una plantilla desde cero. En la pestaña **WhatsApp** hacemos clic en **Nueva plantilla**. En **Trigger** ponemos una palabra corta que sea fácil de recordar, por ejemplo `oferta` —sin poner los dos puntos, solo el nombre—. Ponemos la categoría `Streaming` y una descripción rápida."* |
| Clic en **Elegir imagen/archivo** y seleccionar `promo-streaming.png`. Mostrar la miniatura. | *"Si quieres enviar un flyer junto al mensaje, haces clic en **Elegir imagen/archivo** y seleccionas tu foto. Aquí ya ves la miniatura cargada."* |
| Escribir texto en el editor usando botones **Negrita (`*`)**, **Cursiva (`_`)**, botón **Emojis** y botón **📅 Fecha**. Señalar la **burbuja de vista previa** a la derecha. | *"Ahora redactamos el mensaje. Fíjate que tienes barra de estilos nativos de WhatsApp: negrita, cursiva, tachado, listas y selector de emojis. Y lo mejor: a la derecha ves la **vista previa en vivo** exactamente como le va a llegar a tu cliente en WhatsApp. Incluso puedes insertar la fecha del día automáticamente con un clic. Cuando quede listo, pulsas **Guardar Trigger**."* |

---

### Bloque 4 — Demo en Vivo en WhatsApp: Menú `..` y Categorías (`2:30 – 3:45`)

| En Pantalla | Voz / Teleprompter |
| :--- | :--- |
| Cambiar a **WhatsApp Web**. Escribir `..` en el chat. Mostrar el popup flotante con pestañas arriba (`Todas \| Streaming \| ...`). | *"Ahora probémoslo en acción. Entramos a WhatsApp, vamos al chat de un cliente y simplemente escribimos dos puntos seguidos: `..`. Al instante aparece esta lista flotante encima del chat sin quitarte el foco del teclado."* |
| Pulsar flechas **←** y **→** para cambiar de categoría; luego escribir `of` (`..of`) y pulsar **Enter**. | *"Si tienes muchas respuestas, puedes cambiar de categoría directamente con las flechas **izquierda y derecha** del teclado, o seguir escribiendo para filtrar al instante, por ejemplo `..of`. Presionamos **Enter**… y listo: KeyFlow borra lo que escribiste, pega la imagen en WhatsApp y escribe tu texto con el formato perfecto."* |
| *(Tip rápido)* Mostrar brevemente el ícono de **filtro avanzado** junto a *Buscar trigger...* dentro de KeyFlow. | *"Y dentro de la app también tienes este botón de filtro junto al buscador para ordenar tus plantillas por categoría."* |

---

### Bloque 5 — Macros Inteligentes con Caso Real Streaming (`3:45 – 5:00`)

| En Pantalla | Voz / Teleprompter |
| :--- | :--- |
| Ir a **Guía y Tutorial** -> clic en **Cargar pack Streaming**. Mostrar las plantillas cargadas (`bienvenida`, `precios`, `pagos`, `entrega`, `soporte`, `renovar`). | *"¿No quieres empezar desde cero? Entra a **Guía y Tutorial**, donde además de la explicación de cada botón, tienes el botón **Cargar pack Streaming**. Con un clic se instalan 8 plantillas reales pensadas para vender y dar soporte de Netflix, Disney+, Max y Prime Video."* |
| Ir al Bloc de notas/Excel, copiar `cliente.demo@streamplus.com \| Clave2026` (`Ctrl+C`). Volver a WhatsApp y escribir `..entrega` + `Enter`. | *"Mira estas dos funciones que ahorran muchísimo tiempo. Primero, **`{{clipboard}}` y `{{cursor}}`**: supongamos que copias el correo y la clave desde tu Excel con `Ctrl+C`. Vas a WhatsApp, escribes `..entrega` y presionas `Enter`. KeyFlow arma todo el mensaje de entrega, pega automáticamente lo que tenías copiado dentro de un bloque fácil de copiar y deja el cursor parado exactamente donde escribes el nombre del perfil."* |
| En WhatsApp escribir `..pagos` + `Enter` -> aparece el mini selector de métodos de pago -> elegir `Binance Pay (USDT)`. | *"Y segundo, **`{{select}}`**: si tienes 4 métodos de pago o 4 plataformas distintas, no necesitas crear 4 triggers. Con `..pagos` se abre un selector rápido para elegir Transferencia, QR, Binance o PayPal en un segundo."* |

---

### Bloque 6 — Respaldo Portable `.zip`, Acerca de y Cierre (`5:00 – 6:00`)

| En Pantalla | Voz / Teleprompter |
| :--- | :--- |
| Ir a **Ajustes** -> señalar **Exportar respaldo (.zip)** y **Importar (.zip / .json)**. | *"Si algún día cambias de computadora o quieres pasarle tus plantillas a alguien de tu equipo, entras a **Ajustes** y haces clic en **Exportar respaldo (.zip)**. Ese archivo guarda todos tus triggers junto con todas tus imágenes adjuntas, listo para importarlo en otro equipo."* |
| Ir a **Acerca de...** mostrando el logo de **INFOSYSTEM** y el correo `infosystem.tarija@gmail.com`. | *"Por último, en la pestaña **Acerca de...** tienes mi contacto directo (`infosystem.tarija@gmail.com`) por si tienes alguna sugerencia o necesitas soporte. Si te sirvió KeyFlow, dale me gusta, suscríbete y déjame en los comentarios qué otra función te gustaría ver. ¡Nos vemos en el próximo video!"* |

---

## 3. Descripción Lista para Copiar en YouTube / Facebook

```text
⚡ KeyFlow v1.0.0 — Respuestas Rápidas con Imágenes y Texto para WhatsApp en Windows (GRATIS)

Optimiza tu atención al cliente y ventas por WhatsApp sin copiar y pegar lo mismo todo el día. Escribe ".." en WhatsApp Web o Desktop, elige tu plantilla y envía texto formateado, precios, datos de pago o imágenes con caption en segundos.

📥 DESCARGA OFICIAL (Windows 10/11):
👉 https://github.com/gutierrezcarlos510/KeyFlow/releases/tag/v1.0.0

📌 Capítulos del video:
0:00 Cómo funciona KeyFlow en vivo (Demo WhatsApp)
0:30 Descarga, instalación y aviso de SmartScreen
1:10 Crear una plantilla de WhatsApp con imagen y vista previa
2:30 Menú rápido ".." y filtro por categorías (← / →)
3:45 Pack Streaming y macros mágicas ({{clipboard}}, {{cursor}}, {{select}})
5:00 Exportar respaldo portable (.zip) con imágenes y contacto

🛠️ Desarrollado por Ing. Carlos Franz Gutierrez Gutierrez — INFOSYSTEM (Bolivia)
📩 Soporte o mejoras: infosystem.tarija@gmail.com
```
