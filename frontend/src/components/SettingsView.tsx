import { Activity, Download, Upload, Sliders } from "lucide-react";
import { getBackend } from "../api";
import type { Settings, StatusInfo } from "../types";

interface Props {
  settings: Settings;
  status: StatusInfo;
  onSaveSettings: (cfg: Settings) => Promise<void>;
  onRefresh: () => Promise<void>;
  onNotify: (msg: string) => void;
}

export function SettingsView({
  settings,
  status,
  onSaveSettings,
  onRefresh,
  onNotify,
}: Props) {
  const handleExport = async () => {
    try {
      const path = await getBackend().ExportBackupDialog();
      if (path) onNotify(`Respaldo guardado en ${path}`);
    } catch (e) {
      onNotify(`Error exportando respaldo: ${String(e)}`);
    }
  };

  const handleImport = async () => {
    try {
      const n = await getBackend().ImportBackupDialog();
      if (n > 0) {
        await onRefresh();
        onNotify(`Respaldo restaurado (${n} snippets importados).`);
      }
    } catch (e) {
      onNotify(`Error importando respaldo: ${String(e)}`);
    }
  };

  return (
    <div className="grid grid-cols-12 gap-4 h-full overflow-y-auto pr-1">
      <div className="col-span-7 space-y-4">
        <div className="bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl p-4 space-y-3">
          <h2 className="text-sm font-semibold flex items-center gap-2">
            <Sliders className="w-4 h-4 text-teal-500" />
            Motor de Expansión e Inyección
          </h2>

          <div className="grid grid-cols-2 gap-3 text-xs">
            <label className="flex items-center gap-2 col-span-2 cursor-pointer">
              <input
                type="checkbox"
                checked={settings.expanderEnabled}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    expanderEnabled: e.target.checked,
                  })
                }
                className="accent-teal-500"
              />
              Text Expander activado
            </label>

            <div className="col-span-2">
              <label className="block text-slate-500 dark:text-slate-400 mb-1">
                Caracteres delimitadores
              </label>
              <input
                value={settings.delimiters}
                onChange={(e) =>
                  onSaveSettings({ ...settings, delimiters: e.target.value })
                }
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 font-mono"
              />
            </div>

            <label className="flex items-center gap-2 cursor-pointer">
              <input
                type="checkbox"
                checked={settings.triggerOnSpace}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    triggerOnSpace: e.target.checked,
                  })
                }
                className="accent-teal-500"
              />
              Disparar con Espacio
            </label>
            <label className="flex items-center gap-2 cursor-pointer">
              <input
                type="checkbox"
                checked={settings.triggerOnTab}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    triggerOnTab: e.target.checked,
                  })
                }
                className="accent-teal-500"
              />
              Disparar con Tab
            </label>
            <label className="flex items-center gap-2 cursor-pointer">
              <input
                type="checkbox"
                checked={settings.triggerOnEnter}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    triggerOnEnter: e.target.checked,
                  })
                }
                className="accent-teal-500"
              />
              Disparar con Enter
            </label>
            <label className="flex items-center gap-2 cursor-pointer">
              <input
                type="checkbox"
                checked={settings.keepDelimiter}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    keepDelimiter: e.target.checked,
                  })
                }
                className="accent-teal-500"
              />
              Conservar separador tras expandir
            </label>

            <div>
              <label className="block text-slate-500 dark:text-slate-400 mb-1">
                Umbral portapapeles (caracteres)
              </label>
              <input
                type="number"
                min={1}
                max={500}
                value={settings.clipboardThreshold}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    clipboardThreshold: Number(e.target.value) || 24,
                  })
                }
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5"
              />
            </div>
            <div>
              <label className="block text-slate-500 dark:text-slate-400 mb-1">
                Espera restauración portapapeles (ms)
              </label>
              <input
                type="number"
                min={20}
                max={1000}
                value={settings.pasteDelayMs}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    pasteDelayMs: Number(e.target.value) || 120,
                  })
                }
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5"
              />
            </div>
          </div>
        </div>

        <div className="bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl p-4 space-y-3 text-xs">
          <h3 className="text-sm font-semibold">Menú Rápido (estilo WhatsApp) y Adjuntos</h3>
          <label className="flex items-center gap-2 cursor-pointer">
            <input
              type="checkbox"
              checked={settings.quickMenuEnabled}
              onChange={(e) =>
                onSaveSettings({
                  ...settings,
                  quickMenuEnabled: e.target.checked,
                })
              }
              className="accent-teal-500"
            />
            Activar menú rápido de triggers al escribir el prefijo
          </label>
          <label className="flex items-center gap-2 cursor-pointer">
            <input
              type="checkbox"
              checked={settings.quickMenuCategoryFilter}
              onChange={(e) =>
                onSaveSettings({
                  ...settings,
                  quickMenuCategoryFilter: e.target.checked,
                })
              }
              className="accent-teal-500"
            />
            Filtrar por categoría con pestañas (← / →) en el menú rápido
          </label>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-slate-500 dark:text-slate-400 mb-1">
                Prefijo de activación
              </label>
              <input
                value={settings.quickMenuPrefix}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    quickMenuPrefix: e.target.value,
                  })
                }
                placeholder=".."
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 font-mono"
              />
            </div>
            <div>
              <label className="block text-slate-500 dark:text-slate-400 mb-1">
                Espera vista previa adjunto (ms)
              </label>
              <input
                type="number"
                min={100}
                max={5000}
                value={settings.attachmentCaptionDelayMs}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    attachmentCaptionDelayMs: Number(e.target.value) || 600,
                  })
                }
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5"
              />
            </div>
          </div>
        </div>

        <div className="bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl p-4 space-y-3 text-xs">
          <h3 className="text-sm font-semibold">Sistema y Respaldos</h3>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-slate-500 dark:text-slate-400 mb-1">
                Atajo global de pausa
              </label>
              <input
                value={settings.pauseHotkey}
                onChange={(e) =>
                  onSaveSettings({ ...settings, pauseHotkey: e.target.value })
                }
                placeholder="Ctrl+Alt+P"
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 font-mono"
              />
            </div>
            <div>
              <label className="block text-slate-500 dark:text-slate-400 mb-1">
                Tema de la interfaz y popup
              </label>
              <select
                value={settings.theme}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    theme: e.target.value as Settings["theme"],
                  })
                }
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5"
              >
                <option value="dark">Oscuro</option>
                <option value="light">Claro</option>
              </select>
            </div>
          </div>

          <label className="flex items-center gap-2 cursor-pointer pt-1">
            <input
              type="checkbox"
              checked={settings.startWithWindows}
              onChange={(e) =>
                onSaveSettings({
                  ...settings,
                  startWithWindows: e.target.checked,
                })
              }
              className="accent-teal-500"
            />
            Iniciar automáticamente con Windows (oculto en bandeja)
          </label>

          <div className="flex gap-2 pt-2">
            <button
              onClick={handleExport}
              className="px-3 py-1.5 rounded-lg bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 flex items-center gap-1.5 cursor-pointer"
            >
              <Download className="w-3.5 h-3.5 text-teal-500" /> Exportar respaldo (.zip)
            </button>
            <button
              onClick={handleImport}
              className="px-3 py-1.5 rounded-lg bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 flex items-center gap-1.5 cursor-pointer"
            >
              <Upload className="w-3.5 h-3.5 text-teal-500" /> Importar (.zip / .json)
            </button>
          </div>
        </div>
      </div>

      {/* Diagnóstico en vivo */}
      <div className="col-span-5 space-y-4">
        <div className="bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl p-4 space-y-3 text-xs">
          <h2 className="text-sm font-semibold flex items-center gap-2">
            <Activity className="w-4 h-4 text-teal-500" />
            Diagnóstico en Vivo
          </h2>

          <div className="space-y-2 text-slate-700 dark:text-slate-300">
            <div className="flex justify-between py-1 border-b border-slate-200 dark:border-slate-800">
              <span className="text-slate-500 dark:text-slate-400">Estado Hook Win32</span>
              <span
                className={
                  status.diagnostics.hookActive
                    ? "text-emerald-600 dark:text-emerald-400 font-medium"
                    : "text-rose-600 dark:text-rose-400 font-medium"
                }
              >
                {status.diagnostics.hookActive ? "Activo" : "Inactivo"}
              </span>
            </div>
            <div className="flex justify-between py-1 border-b border-slate-200 dark:border-slate-800">
              <span className="text-slate-500 dark:text-slate-400">Modo de ejecución</span>
              <span>{status.portable ? "Portable (--portable)" : "Instalado (%APPDATA%)"}</span>
            </div>
            <div className="py-1 border-b border-slate-200 dark:border-slate-800">
              <div className="text-slate-500 dark:text-slate-400 mb-0.5">Ruta de datos SQLite</div>
              <code className="text-[11px] text-teal-700 dark:text-teal-300 break-all">
                {status.dataDir}
              </code>
            </div>
            <div className="flex justify-between py-1 border-b border-slate-200 dark:border-slate-800">
              <span className="text-slate-500 dark:text-slate-400">Último proceso activo</span>
              <code className="text-teal-700 dark:text-teal-300">
                {status.diagnostics.lastProcess || "—"}
              </code>
            </div>
            <div className="py-1 border-b border-slate-200 dark:border-slate-800">
              <div className="text-slate-500 dark:text-slate-400 mb-0.5">Título de ventana</div>
              <div className="truncate text-slate-800 dark:text-slate-200">
                {status.diagnostics.lastWindowTitle || "—"}
              </div>
            </div>
            <div className="flex justify-between py-1 border-b border-slate-200 dark:border-slate-800">
              <span className="text-slate-500 dark:text-slate-400">Detección de caret</span>
              <span>
                {status.diagnostics.lastCaretMethod
                  ? `${status.diagnostics.lastCaretMethod.toUpperCase()} (${status.diagnostics.lastCaretX}, ${status.diagnostics.lastCaretY})`
                  : "—"}
              </span>
            </div>
            <div className="py-1">
              <div className="text-slate-500 dark:text-slate-400 mb-0.5">Última acción</div>
              <div className="text-slate-800 dark:text-slate-200">
                {status.diagnostics.lastAction || "Esperando actividad..."}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
