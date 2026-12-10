import { useMemo, useState } from "react";
import {
  Plus,
  Search,
  Trash2,
  Upload,
  Sparkles,
  Check,
  Terminal,
  Paperclip,
  X,
} from "lucide-react";
import { getBackend } from "../api";
import type { Snippet } from "../types";

interface Props {
  snippets: Snippet[];
  onRefresh: () => Promise<void>;
  onNotify: (msg: string) => void;
}

const emptySnippet = (): Snippet => ({
  id: 0,
  trigger: "",
  description: "",
  category: "General",
  content: "",
  options: [],
  triggerMode: "separator",
  caseMode: "smart",
  appFilterMode: "all",
  appFilterList: [],
  enabled: true,
  usageCount: 0,
  updatedAt: "",
  attachmentPath: "",
  attachmentAnyApp: false,
  autoSendEnter: false,
});

const macroChips = [
  { label: "Fecha", token: "{{date:DD/MM/YYYY}}" },
  { label: "Hora", token: "{{time:HH:mm}}" },
  { label: "Portapapeles", token: "{{clipboard}}" },
  { label: "Cursor", token: "{{cursor}}" },
  { label: "Opciones", token: "{{select:Opción 1|Opción 2|Opción 3}}" },
];

export function SnippetsView({ snippets, onRefresh, onNotify }: Props) {
  const [search, setSearch] = useState("");
  const [categoryFilter, setCategoryFilter] = useState("ALL");
  const [draft, setDraft] = useState<Snippet>(snippets[0] ?? emptySnippet());
  const [appsInput, setAppsInput] = useState(
    (snippets[0]?.appFilterList ?? []).join(", "),
  );
  const [optionsInput, setOptionsInput] = useState(
    (snippets[0]?.options ?? []).join("\n"),
  );
  const [previewText, setPreviewText] = useState<string>("");
  const [sandboxText, setSandboxText] = useState<string>("");
  const [saving, setSaving] = useState(false);

  const categories = useMemo(() => {
    const set = new Set(snippets.map((s) => s.category || "General"));
    return ["ALL", ...Array.from(set).sort()];
  }, [snippets]);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return snippets.filter((s) => {
      if (categoryFilter !== "ALL" && s.category !== categoryFilter) return false;
      if (!q) return true;
      return (
        s.trigger.toLowerCase().includes(q) ||
        s.description.toLowerCase().includes(q) ||
        s.content.toLowerCase().includes(q)
      );
    });
  }, [snippets, search, categoryFilter]);

  const selectSnippet = (sn: Snippet) => {
    setDraft({ ...sn });
    setAppsInput((sn.appFilterList ?? []).join(", "));
    setOptionsInput((sn.options ?? []).join("\n"));
    setPreviewText("");
  };

  const handleNew = () => {
    const n = emptySnippet();
    setDraft(n);
    setAppsInput("");
    setOptionsInput("");
    setPreviewText("");
  };

  const handleSave = async () => {
    if (!draft.trigger.trim()) {
      onNotify("El trigger no puede estar vacío.");
      return;
    }
    setSaving(true);
    try {
      const payload: Snippet = {
        ...draft,
        trigger: draft.trigger.trim(),
        category: draft.category.trim() || "General",
        appFilterList: appsInput
          .split(",")
          .map((x) => x.trim())
          .filter(Boolean),
        options: optionsInput
          .split("\n")
          .map((x) => x.trim())
          .filter(Boolean),
      };
      const saved = await getBackend().SaveSnippet(payload);
      await onRefresh();
      selectSnippet(saved);
      onNotify(`Snippet '${saved.trigger}' guardado.`);
    } catch (e) {
      onNotify(`Error guardando: ${String(e)}`);
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (id: number) => {
    if (id <= 0) return;
    try {
      await getBackend().DeleteSnippet(id);
      await onRefresh();
      handleNew();
      onNotify("Snippet eliminado.");
    } catch (e) {
      onNotify(`Error eliminando: ${String(e)}`);
    }
  };

  const handleToggleEnabled = async (sn: Snippet) => {
    try {
      await getBackend().SaveSnippet({ ...sn, enabled: !sn.enabled });
      await onRefresh();
    } catch (e) {
      onNotify(`Error actualizando: ${String(e)}`);
    }
  };

  const handlePreview = async () => {
    try {
      const res = await getBackend().PreviewMacro(draft.content);
      setPreviewText(
        res.Options && res.Options.length > 0
          ? `[Menú de opciones: ${res.Options.join(" | ")}]\n\n${res.Text}`
          : res.Text,
      );
    } catch (e) {
      onNotify(`Error previsualizando: ${String(e)}`);
    }
  };

  const handlePickAttachment = async () => {
    try {
      const relPath = await getBackend().PickAttachmentDialog();
      if (relPath) {
        setDraft((d) => ({ ...d, attachmentPath: relPath }));
      }
    } catch (e) {
      onNotify(`Error adjuntando archivo: ${String(e)}`);
    }
  };

  const handleImportFKP = async () => {
    try {
      const count = await getBackend().ImportFKPDialog();
      if (count > 0) {
        await onRefresh();
        onNotify(`Importados ${count} snippets desde .fkp.`);
      }
    } catch (e) {
      onNotify(`Error importando .fkp: ${String(e)}`);
    }
  };

  return (
    <div className="grid grid-cols-12 gap-4 h-full min-h-0">
      {/* Lista izquierda */}
      <div className="col-span-5 flex flex-col bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl overflow-hidden min-h-0">
        <div className="p-3 border-b border-slate-200 dark:border-slate-800 space-y-2">
          <div className="flex items-center gap-2">
            <div className="relative flex-1">
              <Search className="w-4 h-4 text-slate-400 absolute left-2.5 top-2.5" />
              <input
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder="Buscar trigger o contenido..."
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg pl-8 pr-3 py-1.5 text-sm focus:outline-none focus:border-teal-500"
              />
            </div>
            <button
              onClick={handleNew}
              className="px-2.5 py-1.5 rounded-lg bg-teal-600 hover:bg-teal-500 text-white text-xs font-medium flex items-center gap-1 cursor-pointer"
            >
              <Plus className="w-3.5 h-3.5" /> Nuevo
            </button>
            <button
              onClick={handleImportFKP}
              title="Importar frases (.fkp)"
              className="px-2.5 py-1.5 rounded-lg bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-xs font-medium flex items-center gap-1 cursor-pointer"
            >
              <Upload className="w-3.5 h-3.5" /> .fkp
            </button>
          </div>

          <div className="flex gap-1.5 overflow-x-auto pb-0.5">
            {categories.map((cat) => (
              <button
                key={cat}
                onClick={() => setCategoryFilter(cat)}
                className={`px-2 py-0.5 rounded text-xs whitespace-nowrap cursor-pointer ${
                  categoryFilter === cat
                    ? "bg-teal-500/20 text-teal-700 dark:text-teal-300 border border-teal-500/40"
                    : "bg-slate-100 dark:bg-slate-800/70 text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200"
                }`}
              >
                {cat === "ALL" ? "Todas" : cat}
              </button>
            ))}
          </div>
        </div>

        <div className="flex-1 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800/70">
          {filtered.map((sn) => {
            const active = draft.id === sn.id && sn.id !== 0;
            return (
              <div
                key={sn.id}
                onClick={() => selectSnippet(sn)}
                className={`p-3 cursor-pointer transition-colors flex items-start justify-between gap-2 ${
                  active ? "bg-teal-50 dark:bg-teal-950/40" : "hover:bg-slate-50 dark:hover:bg-slate-800/40"
                }`}
              >
                <div className="min-w-0">
                  <div className="flex items-center gap-2">
                    <code className="text-xs font-semibold px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-teal-700 dark:text-teal-300">
                      {sn.trigger}
                    </code>
                    <span className="text-[11px] text-slate-500">
                      {sn.triggerMode === "immediate" ? "Inmediato" : "Separador"}
                    </span>
                    {sn.attachmentPath && (
                      <span
                        title={`Adjunto: ${sn.attachmentPath}`}
                        className="inline-flex items-center gap-0.5 text-[10px] px-1.5 py-0.5 rounded bg-teal-500/15 text-teal-700 dark:text-teal-300 border border-teal-500/30"
                      >
                        <Paperclip className="w-2.5 h-2.5" />
                        Adjunto
                      </span>
                    )}
                    {sn.usageCount > 0 && (
                      <span className="text-[10px] text-slate-500">
                        · {sn.usageCount} usos
                      </span>
                    )}
                  </div>
                  <p className="text-xs text-slate-600 dark:text-slate-300 truncate mt-1">
                    {sn.description || sn.content}
                  </p>
                </div>
                <input
                  type="checkbox"
                  checked={sn.enabled}
                  onClick={(e) => e.stopPropagation()}
                  onChange={() => handleToggleEnabled(sn)}
                  className="mt-1 accent-teal-500 cursor-pointer"
                />
              </div>
            );
          })}
          {filtered.length === 0 && (
            <div className="p-6 text-center text-xs text-slate-500">
              No hay snippets que coincidan con el filtro.
            </div>
          )}
        </div>
      </div>

      {/* Editor derecho */}
      <div className="col-span-7 flex flex-col gap-3 overflow-y-auto pr-1">
        <div className="bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl p-4 space-y-3">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-semibold text-slate-800 dark:text-slate-200">
              {draft.id > 0 ? `Editando '${draft.trigger}'` : "Nuevo Snippet"}
            </h2>
            <div className="flex items-center gap-2">
              {draft.id > 0 && (
                <button
                  onClick={() => handleDelete(draft.id)}
                  className="px-2.5 py-1.5 rounded-lg bg-rose-50 dark:bg-rose-950/60 hover:bg-rose-100 dark:hover:bg-rose-900/70 text-rose-600 dark:text-rose-300 text-xs flex items-center gap-1 cursor-pointer"
                >
                  <Trash2 className="w-3.5 h-3.5" /> Eliminar
                </button>
              )}
              <button
                onClick={handleSave}
                disabled={saving}
                className="px-3 py-1.5 rounded-lg bg-teal-600 hover:bg-teal-500 text-white disabled:opacity-50 text-xs font-medium flex items-center gap-1 cursor-pointer"
              >
                <Check className="w-3.5 h-3.5" />
                {saving ? "Guardando..." : "Guardar"}
              </button>
            </div>
          </div>

          <div className="grid grid-cols-3 gap-3">
            <div>
              <label className="block text-[11px] text-slate-500 dark:text-slate-400 mb-1">Trigger</label>
              <input
                value={draft.trigger}
                onChange={(e) => setDraft({ ...draft, trigger: e.target.value })}
                placeholder="ej. btw, saludo"
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 text-sm font-mono focus:outline-none focus:border-teal-500"
              />
            </div>
            <div>
              <label className="block text-[11px] text-slate-500 dark:text-slate-400 mb-1">Categoría</label>
              <input
                value={draft.category}
                onChange={(e) => setDraft({ ...draft, category: e.target.value })}
                placeholder="General"
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 text-sm focus:outline-none focus:border-teal-500"
              />
            </div>
            <div>
              <label className="block text-[11px] text-slate-500 dark:text-slate-400 mb-1">Descripción</label>
              <input
                value={draft.description}
                onChange={(e) => setDraft({ ...draft, description: e.target.value })}
                placeholder="Nota breve"
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 text-sm focus:outline-none focus:border-teal-500"
              />
            </div>
          </div>

          <div className="grid grid-cols-3 gap-3">
            <div>
              <label className="block text-[11px] text-slate-500 dark:text-slate-400 mb-1">Modo de disparo</label>
              <select
                value={draft.triggerMode}
                onChange={(e) =>
                  setDraft({
                    ...draft,
                    triggerMode: e.target.value as Snippet["triggerMode"],
                  })
                }
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 text-xs focus:outline-none focus:border-teal-500"
              >
                <option value="separator">Por separador (Espacio/Tab/Signo)</option>
                <option value="immediate">Inmediato al completar</option>
              </select>
            </div>
            <div>
              <label className="block text-[11px] text-slate-500 dark:text-slate-400 mb-1">Mayúsculas</label>
              <select
                value={draft.caseMode}
                onChange={(e) =>
                  setDraft({
                    ...draft,
                    caseMode: e.target.value as Snippet["caseMode"],
                  })
                }
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 text-xs focus:outline-none focus:border-teal-500"
              >
                <option value="smart">Smart-Case (adaptativo)</option>
                <option value="insensitive">Insensible (texto fijo)</option>
                <option value="exact">Coincidencia exacta</option>
              </select>
            </div>
            <div>
              <label className="block text-[11px] text-slate-500 dark:text-slate-400 mb-1">Filtro por app</label>
              <select
                value={draft.appFilterMode}
                onChange={(e) =>
                  setDraft({
                    ...draft,
                    appFilterMode: e.target.value as Snippet["appFilterMode"],
                  })
                }
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 text-xs focus:outline-none focus:border-teal-500"
              >
                <option value="all">Todas las aplicaciones</option>
                <option value="allow">Solo procesos listados</option>
                <option value="deny">Excluir procesos listados</option>
              </select>
            </div>
          </div>

          {draft.appFilterMode !== "all" && (
            <div>
              <label className="block text-[11px] text-slate-500 dark:text-slate-400 mb-1">
                Procesos (.exe separados por coma)
              </label>
              <input
                value={appsInput}
                onChange={(e) => setAppsInput(e.target.value)}
                placeholder="notepad.exe, code.exe, chrome.exe"
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 text-xs font-mono focus:outline-none focus:border-teal-500"
              />
            </div>
          )}

          <div>
            <div className="flex items-center justify-between mb-1">
              <label className="text-[11px] text-slate-500 dark:text-slate-400">Contenido / Macros</label>
              <div className="flex flex-wrap gap-1">
                {macroChips.map((chip) => (
                  <button
                    key={chip.label}
                    type="button"
                    onClick={() =>
                      setDraft((d) => ({ ...d, content: d.content + chip.token }))
                    }
                    className="px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-[10px] text-teal-700 dark:text-teal-300 cursor-pointer"
                  >
                    + {chip.label}
                  </button>
                ))}
              </div>
            </div>
            <textarea
              rows={5}
              value={draft.content}
              onChange={(e) => setDraft({ ...draft, content: e.target.value })}
              placeholder="Escribe el texto de expansión..."
              className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg p-2.5 text-sm font-mono focus:outline-none focus:border-teal-500"
            />
          </div>

          <div>
            <label className="block text-[11px] text-slate-500 dark:text-slate-400 mb-1">
              Variantes de menú rápido (opcional, 1 opción por línea; tiene prioridad sobre contenido)
            </label>
            <textarea
              rows={2}
              value={optionsInput}
              onChange={(e) => setOptionsInput(e.target.value)}
              placeholder="Opción A&#10;Opción B"
              className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg p-2 text-xs font-mono focus:outline-none focus:border-teal-500"
            />
          </div>

          <div className="bg-slate-50 dark:bg-slate-950/70 border border-slate-200 dark:border-slate-800 rounded-lg p-3 space-y-2">
            <div className="flex items-center justify-between gap-2">
              <div className="flex items-center gap-1.5 text-xs font-medium text-slate-700 dark:text-slate-300">
                <Paperclip className="w-3.5 h-3.5 text-teal-500" />
                Adjunto (Imagen o archivo para WhatsApp; el contenido se usa como caption)
              </div>
              <div className="flex items-center gap-1.5">
                <button
                  type="button"
                  onClick={handlePickAttachment}
                  className="px-2.5 py-1 rounded-md bg-slate-200 dark:bg-slate-800 hover:bg-slate-300 dark:hover:bg-slate-700 text-xs text-teal-700 dark:text-teal-300 cursor-pointer"
                >
                  {draft.attachmentPath ? "Cambiar archivo" : "Adjuntar archivo/imagen"}
                </button>
                {draft.attachmentPath && (
                  <button
                    type="button"
                    onClick={() => setDraft((d) => ({ ...d, attachmentPath: "" }))}
                    title="Quitar adjunto"
                    className="p-1 rounded-md bg-slate-200 dark:bg-slate-800 hover:bg-rose-100 dark:hover:bg-rose-900/60 text-slate-500 hover:text-rose-500 cursor-pointer"
                  >
                    <X className="w-3.5 h-3.5" />
                  </button>
                )}
              </div>
            </div>
            {draft.attachmentPath && (
              <div className="text-[11px] text-teal-700 dark:text-teal-300 font-mono truncate">
                Archivo: {draft.attachmentPath}
              </div>
            )}
            <div className="flex flex-wrap gap-4 text-xs text-slate-600 dark:text-slate-300 pt-0.5">
              <label className="flex items-center gap-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={draft.autoSendEnter}
                  onChange={(e) =>
                    setDraft({ ...draft, autoSendEnter: e.target.checked })
                  }
                  className="accent-teal-500"
                />
                Auto-enviar (Enter) tras el caption
              </label>
              <label className="flex items-center gap-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={draft.attachmentAnyApp}
                  onChange={(e) =>
                    setDraft({ ...draft, attachmentAnyApp: e.target.checked })
                  }
                  className="accent-teal-500"
                />
                Permitir adjunto en cualquier app (no solo WhatsApp)
              </label>
            </div>
          </div>

          <div className="flex items-center justify-between pt-1">
            <button
              type="button"
              onClick={handlePreview}
              className="px-2.5 py-1 rounded-lg bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-xs flex items-center gap-1 cursor-pointer"
            >
              <Sparkles className="w-3.5 h-3.5 text-teal-500" /> Probar Macros
            </button>
            <label className="flex items-center gap-2 text-xs text-slate-700 dark:text-slate-300 cursor-pointer">
              <input
                type="checkbox"
                checked={draft.enabled}
                onChange={(e) => setDraft({ ...draft, enabled: e.target.checked })}
                className="accent-teal-500"
              />
              Snippet activo
            </label>
          </div>

          {previewText && (
            <pre className="bg-slate-50 dark:bg-slate-950 border border-teal-500/30 rounded-lg p-2.5 text-xs text-teal-800 dark:text-teal-200 whitespace-pre-wrap">
              {previewText}
            </pre>
          )}
        </div>

        {/* Sandbox */}
        <div className="bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl p-3 space-y-1.5">
          <div className="flex items-center gap-1.5 text-xs font-medium text-slate-700 dark:text-slate-300">
            <Terminal className="w-3.5 h-3.5 text-teal-500" />
            Sandbox de prueba en vivo (escribe aquí un trigger guardado para probar el hook y popup)
          </div>
          <textarea
            rows={2}
            value={sandboxText}
            onChange={(e) => setSandboxText(e.target.value)}
            placeholder="Prueba escribir aquí 'saludo ' o 'hoy ' o palabras de más de 3 letras..."
            className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg p-2 text-sm focus:outline-none focus:border-teal-500"
          />
        </div>
      </div>
    </div>
  );
}
