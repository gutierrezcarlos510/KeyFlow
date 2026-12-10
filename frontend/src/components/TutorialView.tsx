import { useState } from "react";
import {
  BookOpen,
  Sparkles,
  Rocket,
  Tv,
  Wrench,
  Copy,
  Check,
  FileCode2,
} from "lucide-react";
import { getBackend } from "../api";

interface Props {
  quickMenuPrefix: string;
  onRefresh: () => Promise<void>;
  onGoToWhatsApp: () => void;
  onNotify: (msg: string) => void;
}

type SectionId = "quickstart" | "features" | "streaming" | "scripts";

const streamingExamples = [
  {
    trigger: "bienvenida",
    title: "1. Primer contacto (Saludo consultivo)",
    goal: "Responder en 1 segundo al cliente nuevo presentando Netflix, Disney+, Max y Prime Video.",
    why: "Usa {{cursor}} para dejar el cursor listo justo donde escribes el nombre del cliente.",
    template:
      "👋 ¡Hola {{cursor}}! Bienvenido a *StreamPlus*.\n\nContamos con cuentas garantizadas:\n- 🎬 *Netflix* 4K UHD\n- 🏰 *Disney+* Premium\n- 🟣 *Max (HBO)*\n- 📦 *Prime Video*\n\n¿Qué plataforma te gustaría activar hoy?",
  },
  {
    trigger: "promo",
    title: "2. Imagen de promoción + Caption (Combo)",
    goal: "Enviar tu flyer promocional con texto persuasivo y fecha del día automática.",
    why: "Adjunta tu imagen en la pestaña WhatsApp. Al disparar ..promo en WhatsApp, pega la imagen y luego el texto con {{date:DD/MM/YYYY}}.",
    template:
      "🔥 *PROMO COMBO DEL DÍA* ({{date:DD/MM/YYYY}})\n\nLleva *Netflix + Disney+ + Prime Video* con descuento especial por 30 días.\n✅ Activación inmediata\n✅ Soporte técnico incluido",
  },
  {
    trigger: "precios",
    title: "3. Catálogo de precios con llamada a la acción",
    goal: "Mostrar precios claros con negritas, viñetas y garantía.",
    why: "Usa formato nativo de WhatsApp (*negrita* y > cita) para destacar la garantía.",
    template:
      "📺 *LISTA DE PRECIOS*\n- *Netflix (1 perfil):* $4.50 / mes\n- *Disney+:* $3.50 / mes\n- *Max (HBO):* $3.50 / mes\n- *Prime Video:* $3.00 / mes\n\n> Garantía total durante los 30 días.",
  },
  {
    trigger: "pagos",
    title: "4. Métodos de pago con menú desplegable",
    goal: "Elegir al instante el banco/billetera que pidió el cliente sin tener 4 plantillas distintas.",
    why: "Usa {{select:A|B|C}} para abrir el menú rápido de métodos de pago.",
    template:
      "💳 *DATOS DE PAGO* ({{date:DD/MM/YYYY}})\n\nMétodo: *{{select:Transferencia Bancaria|Pago Móvil / QR|Binance Pay (USDT)|PayPal}}*\n\nEnvíanos la captura para activar de inmediato. ✅",
  },
  {
    trigger: "entrega",
    title: "5. Entrega de credenciales con Portapapeles",
    goal: "Copiar correo y clave de tu Excel (Ctrl+C), escribir ..entrega y enviar todo formateado.",
    why: "Combina {{clipboard}} (pega tus credenciales copiadas dentro de ```monoespaciado```) y {{cursor}} para escribir el número de perfil.",
    template:
      "🎉 *¡CUENTA ACTIVA!* ({{date:DD/MM/YYYY}} {{time:HH:mm}})\n\n🔑 *Acceso:*\n```{{clipboard}}```\n\n👤 *Perfil:* {{cursor}}",
  },
  {
    trigger: "instalar",
    title: "6. Guía de instalación paso a paso",
    goal: "Ayudar al cliente a iniciar sesión en Smart TV o celular sin redactar todo de nuevo.",
    why: "Usa {{select:...}} para personalizar automáticamente el nombre de la plataforma.",
    template:
      "📲 *GUÍA DE INSTALACIÓN — {{select:Netflix|Disney+|Max (HBO)|Prime Video}}*\n\n1. Descarga la app oficial en tu Smart TV o celular.\n2. Selecciona *Iniciar sesión*.\n3. Si pide código en TV, envíanos foto para autorizarlo.",
  },
  {
    trigger: "soporte",
    title: "7. Reporte de error / Soporte técnico",
    goal: "Pedir los 4 datos exactos al cliente para resolver fallos en el primer mensaje.",
    why: "Reduce idas y vueltas pidiendo plataforma, dispositivo, correo y captura.",
    template:
      "🛠️ *REPORTE DE SOPORTE*\n\n1. *Plataforma:* {{select:Netflix|Disney+|Max (HBO)|Prime Video}}\n2. *Dispositivo:* (TV / Celular / PC)\n3. *Correo:* {{cursor}}\n4. *Foto del error* 📸",
  },
  {
    trigger: "renovar",
    title: "8. Recordatorio de renovación mensual",
    goal: "Retener clientes el día que vence su suscripción.",
    why: "Inserta la fecha del día automáticamente con {{date:DD/MM/YYYY}}.",
    template:
      "🔔 *RECORDATORIO DE RENOVACIÓN*\n\nHola {{cursor}}, tu plan vence hoy ({{date:DD/MM/YYYY}}). Si renuevas hoy mantienes tu mismo perfil e historial.",
  },
];

export function TutorialView({
  quickMenuPrefix,
  onRefresh,
  onGoToWhatsApp,
  onNotify,
}: Props) {
  const [section, setSection] = useState<SectionId>("quickstart");
  const [installing, setInstalling] = useState(false);
  const [copiedKey, setCopiedKey] = useState("");

  const handleInstallPack = async () => {
    setInstalling(true);
    try {
      const added = await getBackend().InstallStreamingPack();
      await onRefresh();
      if (added > 0) {
        onNotify(`Se instalaron ${added} plantillas del pack Streaming.`);
        onGoToWhatsApp();
      } else {
        onNotify("Las 8 plantillas del pack Streaming ya están instaladas.");
      }
    } catch (e) {
      onNotify(`Error instalando pack: ${String(e)}`);
    } finally {
      setInstalling(false);
    }
  };

  const copyText = (key: string, txt: string) => {
    void navigator.clipboard.writeText(txt);
    setCopiedKey(key);
    setTimeout(() => setCopiedKey((c) => (c === key ? "" : c)), 1500);
  };

  return (
    <div className="grid grid-cols-12 gap-4 h-full min-h-0">
      {/* Navegación lateral */}
      <div className="col-span-3 flex flex-col gap-3">
        <div className="bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl p-2 space-y-1">
          {[
            { id: "quickstart", label: "Inicio rápido (..)", icon: Rocket },
            { id: "features", label: "Para qué sirve cada función", icon: Wrench },
            { id: "streaming", label: "Caso real: Tienda Streaming", icon: Tv },
            { id: "scripts", label: "8 Plantillas listas", icon: FileCode2 },
          ].map((item) => {
            const Icon = item.icon;
            const active = section === item.id;
            return (
              <button
                key={item.id}
                onClick={() => setSection(item.id as SectionId)}
                className={`w-full px-3 py-2 rounded-lg text-xs font-medium flex items-center gap-2 cursor-pointer text-left ${
                  active
                    ? "bg-teal-600 text-white"
                    : "text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
                }`}
              >
                <Icon className="w-4 h-4 shrink-0" />
                {item.label}
              </button>
            );
          })}
        </div>

        <div className="bg-gradient-to-br from-emerald-600 to-teal-700 text-white rounded-xl p-4 space-y-2.5 shadow-sm">
          <div className="flex items-center gap-2 text-xs font-semibold">
            <Sparkles className="w-4 h-4" />
            Pack Práctico Streaming
          </div>
          <p className="text-[11px] text-emerald-50/90 leading-relaxed">
            Carga en 1 clic 8 triggers reales para vender y dar soporte de Netflix, Disney+, Max y Prime Video por WhatsApp (sin duplicar los existentes).
          </p>
          <button
            onClick={handleInstallPack}
            disabled={installing}
            className="w-full py-2 px-3 rounded-lg bg-white text-emerald-800 hover:bg-emerald-50 font-semibold text-xs cursor-pointer disabled:opacity-60"
          >
            {installing ? "Cargando..." : "Cargar pack Streaming"}
          </button>
        </div>
      </div>

      {/* Contenido del tutorial */}
      <div className="col-span-9 bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl p-6 overflow-y-auto space-y-5 text-sm leading-relaxed">
        {section === "quickstart" && (
          <div className="space-y-4">
            <div className="flex items-center gap-2">
              <BookOpen className="w-5 h-5 text-teal-500" />
              <h2 className="text-lg font-bold">
                Guía Rápida: Cómo usar KeyFlow en WhatsApp todos los días
              </h2>
            </div>

            <div className="grid grid-cols-3 gap-3 text-xs">
              <div className="p-3.5 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 space-y-1">
                <div className="font-bold text-teal-600 dark:text-teal-400">
                  Paso 1 · Crea tu plantilla
                </div>
                <p className="text-slate-600 dark:text-slate-300">
                  En la pestaña <strong>WhatsApp</strong> define un trigger corto (ej. <code>promo</code>), da formato con negritas/emojis, adjunta una imagen si quieres y guarda.
                </p>
              </div>
              <div className="p-3.5 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 space-y-1">
                <div className="font-bold text-teal-600 dark:text-teal-400">
                  Paso 2 · Abre el menú con "{quickMenuPrefix}"
                </div>
                <p className="text-slate-600 dark:text-slate-300">
                  Dentro de WhatsApp Desktop o Web escribe <code>{quickMenuPrefix}</code>. Se abrirá el menú flotante con tus respuestas rápidas.
                </p>
              </div>
              <div className="p-3.5 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 space-y-1">
                <div className="font-bold text-teal-600 dark:text-teal-400">
                  Paso 3 · Filtra y envía
                </div>
                <p className="text-slate-600 dark:text-slate-300">
                  Sigue escribiendo (ej. <code>{quickMenuPrefix}pro</code>) y presiona <strong>Enter</strong>. KeyFlow borra <code>{quickMenuPrefix}pro</code>, pega la imagen (si hay) y escribe tu mensaje.
                </p>
              </div>
            </div>

            <div className="p-4 rounded-xl bg-teal-50 dark:bg-teal-950/30 border border-teal-200 dark:border-teal-800 text-xs space-y-1.5">
              <div className="font-semibold text-teal-800 dark:text-teal-300">
                Dos formas de disparar tus triggers:
              </div>
              <ul className="list-disc pl-5 space-y-1 text-slate-700 dark:text-slate-300">
                <li>
                  <strong>Menú rápido ({quickMenuPrefix}):</strong> ideal cuando no recuerdas el nombre exacto o quieres ver todas tus respuestas disponibles como el <code>/</code> de WhatsApp.
                </li>
                <li>
                  <strong>Expansión directa por separador:</strong> si ya memorizaste un trigger (ej. <code>precios</code>), solo escríbelo y pulsa <strong>Espacio</strong> o <strong>Tab</strong> para expandirlo al vuelo sin abrir menú.
                </li>
              </ul>
            </div>
          </div>
        )}

        {section === "features" && (
          <div className="space-y-4">
            <h2 className="text-lg font-bold">
              ¿Para qué sirve cada botón y función de KeyFlow?
            </h2>

            <div className="space-y-3 text-xs">
              <FeatureCard
                title="Probar Macros (en la pestaña Text Expander)"
                desc="Sirve para verificar cómo quedará tu mensaje final ANTES de enviarlo a un cliente real. Resuelve al instante fechas, horas y lo que tengas copiado en el portapapeles sin tener que abrir WhatsApp."
              />
              <FeatureCard
                title="📍 {{cursor}} — Posición del Cursor"
                desc="Coloca el cursor exactamente donde necesitas completar un dato variable justo después de expandir. Ejemplo: en 'Hola {{cursor}}, tu cuenta vence hoy', KeyFlow escribe toda la frase y retrocede el cursor entre 'Hola ' y la coma para que solo teclees el nombre del cliente."
              />
              <FeatureCard
                title="📋 {{clipboard}} — Portapapeles"
                desc="Inserta automáticamente lo último que copiaste con Ctrl+C. Caso práctico: copias 'correo@gmail.com | Clave123' desde tu Excel de stock, vas a WhatsApp, escribes ..entrega y KeyFlow lo envuelve automáticamente dentro de una plantilla elegante con reglas de uso."
              />
              <FeatureCard
                title="📅 {{date}} y 🕒 {{time}} — Fecha y Hora automática"
                desc="Inserta la fecha o hora actual de Windows (ej. {{date:DD/MM/YYYY}} -> 10/12/2026). Útil para comprobantes de activación, vigencia de combos diarios y recordatorios de vencimiento."
              />
              <FeatureCard
                title="▾ {{select:Opción1|Opción2}} — Menú de Opciones Rápidas"
                desc="Evita crear 4 triggers separados para cada plataforma o banco. Al expandir ..pagos o ..instalar, KeyFlow abre una mini lista para elegir en 1 clic si el cliente pidió Netflix, Disney+, Max o Prime Video."
              />
              <FeatureCard
                title="📎 Adjuntos (Imagen + Caption en WhatsApp)"
                desc="Al adjuntar un flyer o guía visual, KeyFlow copia el archivo al portapapeles de Windows (CF_HDROP), presiona Ctrl+V en WhatsApp, espera 600 ms a que abra la vista previa y escribe el texto del snippet como caption."
              />
              <FeatureCard
                title="📖 Auto Complete y Aprendizaje"
                desc="Mientras escribes palabras de 3 o más letras, sugiere palabras frecuentes en un popup que no roba el foco. Además aprende palabras nuevas que repites (≥5 letras, ignorando números/contraseñas por seguridad)."
              />
              <FeatureCard
                title="📥 Importar .fkp y Respaldo .json"
                desc="• Importar .fkp: permite migrar archivos de frases previos (::trigger::texto) en un clic desde Text Expander.\n• Exportar / Importar JSON (en Ajustes): guarda una copia de seguridad completa de todos tus snippets, palabras aprendidas y configuración para moverlos a otra PC."
              />
            </div>
          </div>
        )}

        {section === "streaming" && (
          <div className="space-y-4">
            <h2 className="text-lg font-bold">
              Caso Real: Operación de Venta y Soporte "StreamPlus" por WhatsApp
            </h2>
            <p className="text-xs text-slate-600 dark:text-slate-300">
              Imagina que vendes cuentas de <strong>Netflix, Disney+, Max (HBO) y Prime Video</strong> y atiendes a 40+ clientes diarios por WhatsApp. Así se estructura el embudo completo usando KeyFlow:
            </p>

            <div className="space-y-2.5 text-xs">
              <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800">
                <strong>1. Atracción y Saludo (<code>..bienvenida</code> + <code>..precios</code>):</strong>{" "}
                Responde al instante con un menú claro de plataformas, precios y garantía en bloque de cita (<code>&gt;</code>), aumentando la confianza desde el primer mensaje.
              </div>
              <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800">
                <strong>2. Venta Cruzada / Upsell (<code>..promo</code> + Imagen Flyer):</strong>{" "}
                Envía la imagen promocional del Combo 3x1 con su caption listo para impulsar tickets más altos sin volver a buscar la foto en carpetas.
              </div>
              <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800">
                <strong>3. Cierre de Pago sin Errores (<code>..pagos</code>):</strong>{" "}
                Con <code>{"{{select:...}}"}</code> eliges el método de pago exacto que pidió el cliente (Transferencia, QR, Binance, PayPal) con la fecha del día.
              </div>
              <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800">
                <strong>4. Entrega en 3 Segundos (<code>..entrega</code>):</strong>{" "}
                Copias usuario y clave de tu Excel (<code>Ctrl+C</code>), escribes <code>..entrega</code> en el chat y KeyFlow los inserta dentro de un bloque monoespaciado fácil de copiar para el cliente, dejando tu cursor justo en <em>Perfil asignado</em>.
              </div>
              <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800">
                <strong>5. Instalación y Soporte Técnico Ordenado (<code>..instalar</code> + <code>..soporte</code>):</strong>{" "}
                Envía guías paso a paso por plataforma y un formulario rápido de 4 puntos para que el cliente te mande foto del error y correo sin perder 10 minutos preguntando.
              </div>
              <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800">
                <strong>6. Retención / Renovación (<code>..renovar</code>):</strong>{" "}
                Avisa el día de vencimiento manteniendo el mismo perfil del cliente y ofreciendo renovación o combo.
              </div>
            </div>
          </div>
        )}

        {section === "scripts" && (
          <div className="space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="text-lg font-bold">
                8 Plantillas Streaming Listas para Usar
              </h2>
              <button
                onClick={handleInstallPack}
                disabled={installing}
                className="px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold cursor-pointer"
              >
                {installing ? "Cargando..." : "Instalar las 8 en mi KeyFlow"}
              </button>
            </div>

            <div className="grid grid-cols-1 gap-3">
              {streamingExamples.map((ex) => (
                <div
                  key={ex.trigger}
                  className="p-3.5 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 space-y-2 text-xs"
                >
                  <div className="flex items-center justify-between gap-2">
                    <div>
                      <span className="font-bold text-slate-800 dark:text-slate-100">
                        {ex.title}
                      </span>
                      <code className="ml-2 px-1.5 py-0.5 rounded bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 font-semibold">
                        {quickMenuPrefix}{ex.trigger}
                      </code>
                    </div>
                    <button
                      onClick={() => copyText(ex.trigger, ex.template)}
                      className="px-2 py-1 rounded bg-slate-200 dark:bg-slate-800 hover:bg-slate-300 dark:hover:bg-slate-700 flex items-center gap-1 cursor-pointer"
                    >
                      {copiedKey === ex.trigger ? (
                        <>
                          <Check className="w-3 h-3 text-emerald-500" /> Copiado
                        </>
                      ) : (
                        <>
                          <Copy className="w-3 h-3" /> Copiar
                        </>
                      )}
                    </button>
                  </div>
                  <p className="text-slate-600 dark:text-slate-400">
                    <strong>Objetivo:</strong> {ex.goal} · <strong>Cómo funciona:</strong> {ex.why}
                  </p>
                  <pre className="p-2.5 rounded-lg bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 whitespace-pre-wrap font-sans text-slate-700 dark:text-slate-200">
                    {ex.template}
                  </pre>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

function FeatureCard({ title, desc }: { title: string; desc: string }) {
  return (
    <div className="p-3.5 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 space-y-1">
      <div className="font-bold text-teal-700 dark:text-teal-300">{title}</div>
      <p className="text-slate-600 dark:text-slate-300 whitespace-pre-line">{desc}</p>
    </div>
  );
}
