import { useMemo, useState } from "react";
import { BookOpen, Trash2, Upload, Brain, Search } from "lucide-react";
import { getBackend } from "../api";
import type { LearnedWord, Settings, Wordlist } from "../types";

interface Props {
  settings: Settings;
  wordlists: Wordlist[];
  learnedWords: LearnedWord[];
  onSaveSettings: (cfg: Settings) => Promise<void>;
  onRefresh: () => Promise<void>;
  onNotify: (msg: string) => void;
}

export function AutoCompleteView({
  settings,
  wordlists,
  learnedWords,
  onSaveSettings,
  onRefresh,
  onNotify,
}: Props) {
  const [filter, setFilter] = useState("");

  const filteredLearned = useMemo(() => {
    const q = filter.trim().toLowerCase();
    if (!q) return learnedWords;
    return learnedWords.filter((w) => w.word.toLowerCase().includes(q));
  }, [learnedWords, filter]);

  const handleImportTxt = async () => {
    try {
      const count = await getBackend().ImportWordlistDialog();
      if (count > 0) {
        await onRefresh();
        onNotify(`Diccionario importado (${count} palabras).`);
      }
    } catch (e) {
      onNotify(`Error importando diccionario: ${String(e)}`);
    }
  };

  const toggleWordlist = async (wl: Wordlist) => {
    try {
      await getBackend().SetWordlistEnabled(wl.id, !wl.enabled);
      await onRefresh();
    } catch (e) {
      onNotify(`Error actualizando diccionario: ${String(e)}`);
    }
  };

  const deleteWordlist = async (id: number) => {
    try {
      await getBackend().DeleteWordlist(id);
      await onRefresh();
      onNotify("Diccionario eliminado.");
    } catch (e) {
      onNotify(`Error eliminando diccionario: ${String(e)}`);
    }
  };

  const deleteLearned = async (word: string) => {
    try {
      await getBackend().DeleteLearnedWord(word);
      await onRefresh();
    } catch (e) {
      onNotify(`Error eliminando palabra aprendida: ${String(e)}`);
    }
  };

  return (
    <div className="grid grid-cols-12 gap-4 h-full min-h-0">
      {/* Configuración + Diccionarios */}
      <div className="col-span-6 flex flex-col gap-4 overflow-y-auto pr-1">
        <div className="bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl p-4 space-y-3">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-semibold flex items-center gap-2">
              <BookOpen className="w-4 h-4 text-teal-500" />
              Motor Auto Complete
            </h2>
            <label className="flex items-center gap-2 text-xs cursor-pointer">
              <input
                type="checkbox"
                checked={settings.autoCompleteEnabled}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    autoCompleteEnabled: e.target.checked,
                  })
                }
                className="accent-teal-500"
              />
              Activado
            </label>
          </div>

          <div className="grid grid-cols-2 gap-3 text-xs">
            <div>
              <label className="block text-slate-500 dark:text-slate-400 mb-1">
                Longitud mínima de prefijo
              </label>
              <input
                type="number"
                min={1}
                max={10}
                value={settings.minPrefixLength}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    minPrefixLength: Number(e.target.value) || 3,
                  })
                }
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5"
              />
            </div>
            <div>
              <label className="block text-slate-500 dark:text-slate-400 mb-1">
                Máximo de sugerencias (1–9)
              </label>
              <input
                type="number"
                min={1}
                max={9}
                value={settings.maxSuggestions}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    maxSuggestions: Number(e.target.value) || 8,
                  })
                }
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5"
              />
            </div>
          </div>

          <div className="grid grid-cols-2 gap-2 text-xs text-slate-700 dark:text-slate-300 pt-1">
            <label className="flex items-center gap-2 cursor-pointer">
              <input
                type="checkbox"
                checked={settings.acceptTab}
                onChange={(e) =>
                  onSaveSettings({ ...settings, acceptTab: e.target.checked })
                }
                className="accent-teal-500"
              />
              Aceptar con Tab
            </label>
            <label className="flex items-center gap-2 cursor-pointer">
              <input
                type="checkbox"
                checked={settings.acceptEnter}
                onChange={(e) =>
                  onSaveSettings({ ...settings, acceptEnter: e.target.checked })
                }
                className="accent-teal-500"
              />
              Aceptar con Enter
            </label>
            <label className="flex items-center gap-2 cursor-pointer">
              <input
                type="checkbox"
                checked={settings.acceptNumbers}
                onChange={(e) =>
                  onSaveSettings({ ...settings, acceptNumbers: e.target.checked })
                }
                className="accent-teal-500"
              />
              Aceptar con teclas 1–9
            </label>
            <label className="flex items-center gap-2 cursor-pointer">
              <input
                type="checkbox"
                checked={settings.appendSpaceOnAccept}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    appendSpaceOnAccept: e.target.checked,
                  })
                }
                className="accent-teal-500"
              />
              Añadir espacio al aceptar
            </label>
            <label className="flex items-center gap-2 col-span-2 cursor-pointer">
              <input
                type="checkbox"
                checked={settings.normalizeAccents}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    normalizeAccents: e.target.checked,
                  })
                }
                className="accent-teal-500"
              />
              Normalizar tildes al buscar (ej. "espec" sugiere "específico")
            </label>
          </div>
        </div>

        {/* Diccionarios */}
        <div className="bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl p-4 space-y-3">
          <div className="flex items-center justify-between">
            <h3 className="text-sm font-semibold">Diccionarios activos</h3>
            <button
              onClick={handleImportTxt}
              className="px-2.5 py-1.5 rounded-lg bg-teal-600 hover:bg-teal-500 text-white text-xs font-medium flex items-center gap-1 cursor-pointer"
            >
              <Upload className="w-3.5 h-3.5" /> Importar .txt
            </button>
          </div>

          <div className="divide-y divide-slate-200 dark:divide-slate-800">
            {wordlists.map((wl) => (
              <div
                key={wl.id}
                className="py-2.5 flex items-center justify-between gap-2"
              >
                <div>
                  <div className="text-sm font-medium text-slate-800 dark:text-slate-200">
                    {wl.name}
                  </div>
                  <div className="text-xs text-slate-500 dark:text-slate-400">
                    Idioma: {wl.language} · {wl.wordCount} palabras
                  </div>
                </div>
                <div className="flex items-center gap-3">
                  <input
                    type="checkbox"
                    checked={wl.enabled}
                    onChange={() => toggleWordlist(wl)}
                    className="accent-teal-500 cursor-pointer"
                  />
                  <button
                    onClick={() => deleteWordlist(wl.id)}
                    className="text-slate-400 hover:text-rose-500 cursor-pointer"
                    title="Eliminar diccionario"
                  >
                    <Trash2 className="w-4 h-4" />
                  </button>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Aprendizaje */}
      <div className="col-span-6 flex flex-col bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl overflow-hidden min-h-0">
        <div className="p-4 border-b border-slate-200 dark:border-slate-800 space-y-3">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-semibold flex items-center gap-2">
              <Brain className="w-4 h-4 text-teal-500" />
              Aprendizaje automático
            </h2>
            <label className="flex items-center gap-2 text-xs cursor-pointer">
              <input
                type="checkbox"
                checked={settings.learnEnabled}
                onChange={(e) =>
                  onSaveSettings({ ...settings, learnEnabled: e.target.checked })
                }
                className="accent-teal-500"
              />
              Aprender palabras nuevas
            </label>
          </div>

          <div className="grid grid-cols-2 gap-3 text-xs">
            <div>
              <label className="block text-slate-500 dark:text-slate-400 mb-1">
                Longitud mínima (letras)
              </label>
              <input
                type="number"
                min={3}
                max={20}
                value={settings.learnMinLength}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    learnMinLength: Number(e.target.value) || 5,
                  })
                }
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5"
              />
            </div>
            <div>
              <label className="block text-slate-500 dark:text-slate-400 mb-1">
                Repeticiones para sugerir
              </label>
              <input
                type="number"
                min={1}
                max={20}
                value={settings.learnThreshold}
                onChange={(e) =>
                  onSaveSettings({
                    ...settings,
                    learnThreshold: Number(e.target.value) || 3,
                  })
                }
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5"
              />
            </div>
          </div>

          <div className="relative">
            <Search className="w-4 h-4 text-slate-400 absolute left-2.5 top-2" />
            <input
              value={filter}
              onChange={(e) => setFilter(e.target.value)}
              placeholder="Filtrar palabras aprendidas..."
              className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg pl-8 pr-3 py-1.5 text-xs focus:outline-none focus:border-teal-500"
            />
          </div>
        </div>

        <div className="flex-1 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800/70">
          {filteredLearned.map((lw) => (
            <div
              key={lw.word}
              className="px-4 py-2 flex items-center justify-between text-xs hover:bg-slate-50 dark:hover:bg-slate-800/30"
            >
              <div>
                <span className="font-medium text-slate-800 dark:text-slate-200">{lw.word}</span>
                <span className="ml-2 text-slate-500">
                  {lw.frequency}×
                  {lw.frequency >= settings.learnThreshold
                    ? " · sugerible"
                    : " · en observación"}
                </span>
              </div>
              <button
                onClick={() => deleteLearned(lw.word)}
                className="text-slate-400 hover:text-rose-500 cursor-pointer"
                title="Olvidar palabra"
              >
                <Trash2 className="w-3.5 h-3.5" />
              </button>
            </div>
          ))}
          {filteredLearned.length === 0 && (
            <div className="p-6 text-center text-xs text-slate-500">
              Aún no hay palabras aprendidas registradas.
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
