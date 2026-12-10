# Guía de Uso y Tutorial Práctico — KeyFlow

> **Caso real de ejemplo**: *StreamPlus*, una tienda digital que vende y da soporte técnico por **WhatsApp** para cuentas de **Netflix, Disney+, Max (HBO) y Prime Video**.

---

## 1. Cómo funciona KeyFlow en el día a día

KeyFlow trabaja en segundo plano (junto al reloj de Windows) y tiene **dos formas de expandir respuestas**:

1. **Menú Rápido estilo WhatsApp (`..`)**:
   - En **WhatsApp Desktop** o **WhatsApp Web**, escribe `..` para abrir una lista flotante con tus triggers.
   - Sigue escribiendo (por ejemplo `..pro`) para filtrar en tiempo real.
   - Pulsa **Enter**, **Tab** o haz clic para reemplazar `..pro` por el mensaje completo (e imagen adjunta si tiene).
2. **Expansión directa por separador**:
   - Si ya memorizaste un trigger (ej. `precios`), escríbelo y pulsa **Espacio** o **Tab**.

---

## 2. Explicación de cada función de KeyFlow

| Función | ¿Para qué sirve? | Ejemplo práctico en Streaming |
| :--- | :--- | :--- |
| **Pestaña WhatsApp** | Constructor enfocado con solo lo necesario: trigger, imagen, negritas/cursivas/listas de WhatsApp, emojis y **burbuja de vista previa en vivo**. | Diseñar el flyer `..promo` viendo exactamente cómo le llegará al cliente antes de guardarlo. |
| **Probar Macros** | Verifica el texto final resuelto **antes** de usarlo en un chat real (evalúa fecha, hora y lo copiado en tu portapapeles). | Comprobar cómo queda `..entrega` con los datos reales que copiaste de Excel. |
| **`{{cursor}}` (Posición del Cursor)** | Deja el cursor en un punto exacto después de expandir el texto. | `Hola {{cursor}}, tu plan vence hoy` -> escribe todo y coloca el cursor tras `Hola ` para escribir el nombre del cliente. |
| **`{{clipboard}}` (Portapapeles)** | Inserta automáticamente lo último que copiaste con `Ctrl+C`. | Copias `correo@mail.com / Clave123` de tu lista, escribes `..entrega` en WhatsApp y KeyFlow arma el mensaje completo con formato. |
| **`{{date}}` y `{{time}}`** | Inserta la fecha y hora actuales de Windows (`{{date:DD/MM/YYYY}}`, `{{time:HH:mm}}`). | Comprobantes de pago, promociones del día y avisos de vencimiento. |
| **`{{select:A\|B\|C}}`** | Abre un mini menú para elegir una variante sin tener que crear 4 triggers distintos. | Un solo `..pagos` para elegir entre Transferencia, Pago Móvil, Binance o PayPal; o `..instalar` para elegir Netflix, Disney+, Max o Prime Video. |
| **Adjunto (Imagen + Caption)** | Copia tu imagen/archivo al portapapeles (`CF_HDROP`), presiona `Ctrl+V` en WhatsApp, espera 600 ms la vista previa y escribe el texto como *caption*. | Enviar con `..promo` la imagen de oferta Combo 3x1 + texto persuasivo en un solo paso. |
| **Auto Complete y Aprendizaje** | Sugiere palabras mientras escribes (≥3 letras) y aprende palabras frecuentes nuevas (≥5 letras, ignorando números/contraseñas). | Autocompletar palabras largas como `suscripción`, `dispositivo`, `verificación`. |
| **Importar `.fkp`** | En **Text Expander -> `.fkp`**, importa listas previas con formato `::trigger::texto`. | Migrar tus frases rápidas antiguas sin volver a teclearlas. |
| **Exportar / Importar `.json`** | En **Ajustes -> Exportar JSON / Importar JSON**, respalda y restaura todos tus snippets, palabras aprendidas y configuración. | Llevar todas tus plantillas de ventas a otra computadora en segundos. |

---

## 3. Estrategia de Ventas y Atención al Cliente (8 Plantillas Streaming)

Puedes cargar estas 8 plantillas automáticamente desde la pestaña **Guía y Tutorial** dentro de KeyFlow haciendo clic en **"Cargar pack Streaming"**:

1. **`bienvenida` (Primer contacto):** Saludo cordial con lista clara de plataformas (*Netflix, Disney+, Max, Prime Video*) y `{{cursor}}` en el nombre.
2. **`promo` (Upsell con imagen):** Adjunta tu flyer promocional en la pestaña **WhatsApp**; al escribir `..promo` en WhatsApp envía imagen + caption con la fecha del día (`{{date:DD/MM/YYYY}}`).
3. **`precios` (Catálogo claro):** Muestra precios por pantalla en negrita (`*texto*`) y garantía destacada en cita (`> texto`).
4. **`pagos` (Cierre rápido):** Usa `{{select:Transferencia Bancaria|Pago Móvil / QR|Binance Pay (USDT)|PayPal}}` para enviar solo el método pedido.
5. **`entrega` (Activación inmediata):** Copias usuario/clave con `Ctrl+C`, escribes `..entrega` y `{{clipboard}}` lo inserta dentro de `` ```código``` `` fácil de copiar, dejando `{{cursor}}` en el perfil.
6. **`instalar` (Guía de uso):** Selector de plataforma con pasos claros para Smart TV / celular.
7. **`soporte` (Reporte técnico ordenado):** Pide en 4 puntos exactos (Plataforma, Dispositivo, Correo y Foto del error) para resolver incidencias al primer mensaje.
8. **`renovar` (Retención):** Recordatorio amable con fecha automática para conservar el perfil e historial del cliente.

---

## 4. Estilos de Fuente Soportados en WhatsApp

En la pestaña **WhatsApp** dispones de barra rápida para todos los formatos oficiales de WhatsApp:
- `*Negrita*` -> **Negrita**
- `_Cursiva_` -> *Cursiva*
- `~Tachado~` -> ~~Tachado~~
- `` ```Monoespaciado``` `` / `` `Código` `` -> `Monoespaciado`
- `> Cita` -> Bloque de cita
- `- Elemento` -> Lista con viñetas
- `1. Elemento` -> Lista numerada
