import { useEffect, useMemo, useRef, useState } from "react";
import {
  Bold,
  Check,
  CheckCheck,
  Code,
  FileText,
  Image as ImageIcon,
  Italic,
  List,
  ListOrdered,
  MessageSquarePlus,
  Paperclip,
  Plus,
  Quote,
  Search,
  SlidersHorizontal,
  Smile,
  Strikethrough,
  Trash2,
  X,
} from "lucide-react";
import { getBackend } from "../api";
import type { Snippet } from "../types";
import {
  parseWhatsAppInline,
  parseWhatsAppLines,
} from "../utils/whatsappFormat";

interface Props {
  snippets: Snippet[];
  quickMenuPrefix: string;
  onRefresh: () => Promise<void>;
  onNotify: (msg: string) => void;
}

const emptyWhatsAppSnippet = (): Snippet => ({
  id: 0,
  trigger: "",
  description: "",
  category: "WhatsApp",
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

const emojiGroups = [
  {
    name: "Ventas y Promos",
    emojis: ["🔥", "⚡", "🎁", "💥", "✨", "🏷️", "🛒", "📣", "👇", "💯"],
  },
  {
    name: "Streaming y TV",
    emojis: ["🎬", "📺", "🍿", "🏰", "🟣", "📦", "🎧", "📱", "💻", "🕹️"],
  },
  {
    name: "Pagos y Cierre",
    emojis: ["💳", "💵", "🏦", "📲", "🧾", "✅", "🤝", "🎉", "🔒", "🔑"],
  },
  {
    name: "Soporte y Ayuda",
    emojis: ["🛠️", "⚠️", "📸", "⏱️", "📌", "📩", "🔄", "❓", "👍", "🙏"],
  },
  {
    name: "Saludos",
    emojis: ["👋", "😊", "🙌", "🌟", "💬", "☀️", "🌙", "💼", "👤", "🔔"],
  },
];

const macroButtons = [
  { label: "📅 Fecha", token: "{{date:DD/MM/YYYY}}", title: "Inserta la fecha actual" },
  { label: "🕒 Hora", token: "{{time:HH:mm}}", title: "Inserta la hora actual" },
  { label: "📋 Portapapeles", token: "{{clipboard}}", title: "Inserta lo que copiaste (Ctrl+C)" },
  { label: "📍 Cursor", token: "{{cursor}}", title: "Deja el cursor en este punto al expandir" },
  { label: "▾ Opciones", token: "{{select:Netflix|Disney+|Max (HBO)|Prime Video}}", title: "Abre menú rápido para elegir una opción" },
];

export function WhatsAppBuilderView({
  snippets,
  quickMenuPrefix,
  onRefresh,
  onNotify,
}: Props) {
  const [search, setSearch] = useState("");
  const [categoryFilter, setCategoryFilter] = useState("ALL");
  const [showFilterMenu, setShowFilterMenu] = useState(false);
  const [draft, setDraft] = useState<Snippet>(() => snippets[0] ?? emptyWhatsAppSnippet());
  const [previewUri, setPreviewUri] = useState<string>("");
  const [showEmojis, setShowEmojis] = useState(false);
  const [saving, setSaving] = useState(false);
  const textareaRef = useRef<HTMLTextAreaElement | null>(null);

  useEffect(() => {
    let cancelled = false;
    if (!draft.attachmentPath) {
      setPreviewUri("");
      return;
    }
    getBackend()
      .GetAttachmentPreview(draft.attachmentPath)
      .then((uri) => {
        if (!cancelled) setPreviewUri(uri || "");
      })
      .catch(() => {
        if (!cancelled) setPreviewUri("");
      });
    return () => {
      cancelled = true;
    };
  }, [draft.attachmentPath]);

  const categoryCounts = useMemo(() => {
    const counts = new Map<string, number>();
    for (const s of snippets) {
      const c = s.category?.trim() || "General";
      counts.set(c, (counts.get(c) ?? 0) + 1);
    }
    return Array.from(counts.entries()).sort((a, b) =>
      a[0].localeCompare(b[0]),
    );
  }, [snippets]);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return snippets.filter((s) => {
      const cat = s.category?.trim() || "General";
      if (categoryFilter !== "ALL" && cat !== categoryFilter) return false;
      if (!q) return true;
      return (
        s.trigger.toLowerCase().includes(q) ||
        s.description.toLowerCase().includes(q) ||
        cat.toLowerCase().includes(q)
      );
    });
  }, [snippets, search, categoryFilter]);

  const insertAroundSelection = (before: string, after: string, fallback: string) => {
    const el = textareaRef.current;
    if (!el) {
      setDraft((d) => ({ ...d, content: d.content + before + fallback + after }));
      return;
    }
    const start = el.selectionStart ?? draft.content.length;
    const end = el.selectionEnd ?? draft.content.length;
    const selected = draft.content.slice(start, end) || fallback;
    const nextText =
      draft.content.slice(0, start) +
      before +
      selected +
      after +
      draft.content.slice(end);
    setDraft((d) => ({ ...d, content: nextText }));
    requestAnimationFrame(() => {
      el.focus();
      const cursorEnd = start + before.length + selected.length + after.length;
      el.setSelectionRange(cursorEnd, cursorEnd);
    });
  };

  const prefixLines = (prefix: string) => {
    const el = textareaRef.current;
    if (!el) {
      setDraft((d) => ({ ...d, content: d.content + `\n${prefix}` }));
      return;
    }
    const start = el.selectionStart ?? draft.content.length;
    const end = el.selectionEnd ?? draft.content.length;
    const selected = draft.content.slice(start, end);
    if (!selected) {
      const needsNewline = start > 0 && draft.content[start - 1] !== "\n";
      const insert = (needsNewline ? "\n" : "") + prefix;
      const next = draft.content.slice(0, start) + insert + draft.content.slice(end);
      setDraft((d) => ({ ...d, content: next }));
      requestAnimationFrame(() => {
        el.focus();
        const pos = start + insert.length;
        el.setSelectionRange(pos, pos);
      });
      return;
    }
    const formatted = selected
      .split("\n")
      .map((line, idx) =>
        prefix === "1. " ? `${idx + 1}. ${line}` : `${prefix}${line}`,
      )
      .join("\n");
    const next = draft.content.slice(0, start) + formatted + draft.content.slice(end);
    setDraft((d) => ({ ...d, content: next }));
  };

  const handlePickAttachment = async () => {
    try {
      const rel = await getBackend().PickAttachmentDialog();
      if (rel) {
        setDraft((d) => ({ ...d, attachmentPath: rel }));
      }
    } catch (e) {
      onNotify(`Error adjuntando archivo: ${String(e)}`);
    }
  };

  const handleSave = async () => {
    if (!draft.trigger.trim()) {
      onNotify("Escribe un nombre de trigger (ej. promo, precios).");
      return;
    }
    setSaving(true);
    try {
      const saved = await getBackend().SaveSnippet({
        ...draft,
        trigger: draft.trigger.trim(),
        category: draft.category.trim() || "WhatsApp",
        enabled: true,
      });
      await onRefresh();
      setDraft(saved);
      onNotify(`Plantilla '${saved.trigger}' guardada. Úsala con ${quickMenuPrefix}${saved.trigger}`);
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
      setDraft(emptyWhatsAppSnippet());
      onNotify("Plantilla eliminada.");
    } catch (e) {
      onNotify(`Error eliminando: ${String(e)}`);
    }
  };

  const parsedLines = useMemo(() => parseWhatsAppLines(draft.content), [draft.content]);

  return (
    <div className="grid grid-cols-12 gap-4 h-full min-h-0">
      {/* Columna izquierda: Lista rápida de triggers */}
      <div className="col-span-3 flex flex-col bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl overflow-hidden min-h-0">
        <div className="p-3 border-b border-slate-200 dark:border-slate-800 space-y-2">
          <button
            onClick={() => setDraft(emptyWhatsAppSnippet())}
            className="w-full py-2 px-3 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold flex items-center justify-center gap-1.5 cursor-pointer shadow-sm"
          >
            <Plus className="w-4 h-4" /> Nueva plantilla WhatsApp
          </button>
          <div className="flex items-center gap-1.5 relative">
            <div className="relative flex-1">
              <Search className="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-2.5" />
              <input
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder="Buscar trigger..."
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg pl-8 pr-2.5 py-1.5 text-xs focus:outline-none focus:border-emerald-500"
              />
            </div>
            <button
              type="button"
              onClick={() => setShowFilterMenu((v) => !v)}
              title="Filtrar por categoría"
              className={`p-1.5 rounded-lg border cursor-pointer transition-colors ${
                categoryFilter !== "ALL"
                  ? "bg-emerald-600 border-emerald-600 text-white"
                  : "bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
              }`}
            >
              <SlidersHorizontal className="w-4 h-4" />
            </button>

            {showFilterMenu && (
              <div className="absolute right-0 top-9 z-20 w-52 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl shadow-lg p-1.5 space-y-0.5 text-xs">
                <button
                  type="button"
                  onClick={() => {
                    setCategoryFilter("ALL");
                    setShowFilterMenu(false);
                  }}
                  className={`w-full px-2.5 py-1.5 rounded-lg flex items-center justify-between cursor-pointer ${
                    categoryFilter === "ALL"
                      ? "bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 font-semibold"
                      : "hover:bg-slate-100 dark:hover:bg-slate-800"
                  }`}
                >
                  <span>Todas las categorías</span>
                  <span className="text-[10px] opacity-70">{snippets.length}</span>
                </button>
                {categoryCounts.map(([cat, cnt]) => (
                  <button
                    key={cat}
                    type="button"
                    onClick={() => {
                      setCategoryFilter(cat);
                      setShowFilterMenu(false);
                    }}
                    className={`w-full px-2.5 py-1.5 rounded-lg flex items-center justify-between cursor-pointer ${
                      categoryFilter === cat
                        ? "bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 font-semibold"
                        : "hover:bg-slate-100 dark:hover:bg-slate-800"
                    }`}
                  >
                    <span className="truncate">{cat}</span>
                    <span className="text-[10px] opacity-70">{cnt}</span>
                  </button>
                ))}
              </div>
            )}
          </div>
          {categoryFilter !== "ALL" && (
            <div className="flex items-center justify-between text-[11px] px-2 py-1 rounded bg-emerald-500/10 text-emerald-700 dark:text-emerald-300">
              <span className="truncate">Categoría: {categoryFilter}</span>
              <button
                type="button"
                onClick={() => setCategoryFilter("ALL")}
                className="underline cursor-pointer"
              >
                Limpiar
              </button>
            </div>
          )}
        </div>

        <div className="flex-1 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800/70">
          {filtered.map((sn) => {
            const active = draft.id === sn.id && sn.id !== 0;
            return (
              <div
                key={sn.id}
                onClick={() => setDraft({ ...sn })}
                className={`p-2.5 cursor-pointer transition-colors ${
                  active
                    ? "bg-emerald-50 dark:bg-emerald-950/40 border-l-2 border-emerald-500"
                    : "hover:bg-slate-50 dark:hover:bg-slate-800/40"
                }`}
              >
                <div className="flex items-center justify-between gap-1.5">
                  <code className="text-xs font-semibold text-emerald-700 dark:text-emerald-300">
                    {sn.trigger}
                  </code>
                  {sn.attachmentPath && (
                    <span className="inline-flex items-center gap-0.5 text-[10px] px-1.5 py-0.5 rounded bg-emerald-500/15 text-emerald-700 dark:text-emerald-300">
                      <Paperclip className="w-2.5 h-2.5" />
                    </span>
                  )}
                </div>
                <p className="text-[11px] text-slate-500 dark:text-slate-400 truncate mt-0.5">
                  {sn.description || sn.content || "Sin descripción"}
                </p>
              </div>
            );
          })}
          {filtered.length === 0 && (
            <div className="p-4 text-center text-xs text-slate-400">
              No hay plantillas todavía.
            </div>
          )}
        </div>
      </div>

      {/* Columna central: Constructor enfocado de plantilla WhatsApp */}
      <div className="col-span-5 flex flex-col gap-3 overflow-y-auto pr-1">
        <div className="bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl p-4 space-y-3">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <MessageSquarePlus className="w-4 h-4 text-emerald-500" />
              <h2 className="text-sm font-semibold">
                {draft.id > 0 ? `Editando ${quickMenuPrefix}${draft.trigger}` : "Crear Mensaje de WhatsApp"}
              </h2>
            </div>
            <div className="flex items-center gap-2">
              {draft.id > 0 && (
                <button
                  onClick={() => handleDelete(draft.id)}
                  title="Eliminar plantilla"
                  className="p-1.5 rounded-lg bg-rose-50 dark:bg-rose-950/60 hover:bg-rose-100 dark:hover:bg-rose-900/70 text-rose-600 dark:text-rose-300 cursor-pointer"
                >
                  <Trash2 className="w-3.5 h-3.5" />
                </button>
              )}
              <button
                onClick={handleSave}
                disabled={saving}
                className="px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-white text-xs font-semibold flex items-center gap-1 cursor-pointer"
              >
                <Check className="w-3.5 h-3.5" />
                {saving ? "Guardando..." : "Guardar Trigger"}
              </button>
            </div>
          </div>

          <div className="grid grid-cols-3 gap-2.5">
            <div>
              <label className="block text-[11px] text-slate-500 dark:text-slate-400 mb-1">
                Trigger (sin "{quickMenuPrefix}")
              </label>
              <input
                value={draft.trigger}
                onChange={(e) => setDraft({ ...draft, trigger: e.target.value })}
                placeholder="ej. promo, precios"
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 text-sm font-mono focus:outline-none focus:border-emerald-500"
              />
            </div>
            <div>
              <label className="block text-[11px] text-slate-500 dark:text-slate-400 mb-1">
                Categoría
              </label>
              <input
                value={draft.category}
                onChange={(e) => setDraft({ ...draft, category: e.target.value })}
                placeholder="Streaming / Ventas"
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 text-xs focus:outline-none focus:border-emerald-500"
              />
            </div>
            <div>
              <label className="block text-[11px] text-slate-500 dark:text-slate-400 mb-1">
                Descripción rápida
              </label>
              <input
                value={draft.description}
                onChange={(e) => setDraft({ ...draft, description: e.target.value })}
                placeholder="Qué envía este mensaje"
                className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 text-xs focus:outline-none focus:border-emerald-500"
              />
            </div>
          </div>

          {/* Imagen o archivo adjunto */}
          <div className="bg-slate-50 dark:bg-slate-950/70 border border-slate-200 dark:border-slate-800 rounded-lg p-2.5 space-y-2">
            <div className="flex items-center justify-between gap-2">
              <div className="flex items-center gap-1.5 text-xs font-medium text-slate-700 dark:text-slate-300">
                <ImageIcon className="w-3.5 h-3.5 text-emerald-500" />
                Imagen o archivo adjunto (opcional)
              </div>
              <div className="flex items-center gap-1.5">
                <button
                  type="button"
                  onClick={handlePickAttachment}
                  className="px-2.5 py-1 rounded-md bg-slate-200 dark:bg-slate-800 hover:bg-slate-300 dark:hover:bg-slate-700 text-xs font-medium cursor-pointer"
                >
                  {draft.attachmentPath ? "Cambiar" : "Elegir imagen/archivo"}
                </button>
                {draft.attachmentPath && (
                  <button
                    type="button"
                    onClick={() => setDraft((d) => ({ ...d, attachmentPath: "" }))}
                    className="p-1 rounded-md bg-slate-200 dark:bg-slate-800 hover:text-rose-500 cursor-pointer"
                    title="Quitar adjunto"
                  >
                    <X className="w-3.5 h-3.5" />
                  </button>
                )}
              </div>
            </div>

            {draft.attachmentPath && (
              <div className="flex items-center gap-2.5">
                {previewUri ? (
                  <img
                    src={previewUri}
                    alt="Adjunto"
                    className="w-12 h-12 rounded-md object-cover border border-slate-300 dark:border-slate-700"
                  />
                ) : (
                  <div className="w-10 h-10 rounded-md bg-slate-200 dark:bg-slate-800 flex items-center justify-center">
                    <FileText className="w-4 h-4 text-slate-500" />
                  </div>
                )}
                <div className="min-w-0 flex-1">
                  <div className="text-[11px] font-mono truncate text-emerald-700 dark:text-emerald-300">
                    {draft.attachmentPath}
                  </div>
                  <label className="flex items-center gap-1.5 text-[11px] text-slate-600 dark:text-slate-400 mt-1 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={draft.autoSendEnter}
                      onChange={(e) =>
                        setDraft({ ...draft, autoSendEnter: e.target.checked })
                      }
                      className="accent-emerald-500"
                    />
                    Auto-enviar (Enter) tras pegar imagen y caption
                  </label>
                </div>
              </div>
            )}
          </div>

          {/* Barra de estilos WhatsApp + Emojis */}
          <div className="space-y-1.5">
            <div className="flex flex-wrap items-center justify-between gap-1 bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg p-1.5">
              <div className="flex flex-wrap items-center gap-1">
                <button
                  type="button"
                  title="Negrita (*texto*)"
                  onClick={() => insertAroundSelection("*", "*", "negrita")}
                  className="p-1.5 rounded hover:bg-slate-200 dark:hover:bg-slate-800 cursor-pointer"
                >
                  <Bold className="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  title="Cursiva (_texto_)"
                  onClick={() => insertAroundSelection("_", "_", "cursiva")}
                  className="p-1.5 rounded hover:bg-slate-200 dark:hover:bg-slate-800 cursor-pointer"
                >
                  <Italic className="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  title="Tachado (~texto~)"
                  onClick={() => insertAroundSelection("~", "~", "tachado")}
                  className="p-1.5 rounded hover:bg-slate-200 dark:hover:bg-slate-800 cursor-pointer"
                >
                  <Strikethrough className="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  title="Monoespaciado (```texto```)"
                  onClick={() => insertAroundSelection("```", "```", "código")}
                  className="px-1.5 py-1 rounded text-[11px] font-mono hover:bg-slate-200 dark:hover:bg-slate-800 cursor-pointer"
                >
                  {"```"}
                </button>
                <button
                  type="button"
                  title="Código en línea (`texto`)"
                  onClick={() => insertAroundSelection("`", "`", "dato")}
                  className="p-1.5 rounded hover:bg-slate-200 dark:hover:bg-slate-800 cursor-pointer"
                >
                  <Code className="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  title="Cita (> texto)"
                  onClick={() => prefixLines("> ")}
                  className="p-1.5 rounded hover:bg-slate-200 dark:hover:bg-slate-800 cursor-pointer"
                >
                  <Quote className="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  title="Lista con viñetas (- item)"
                  onClick={() => prefixLines("- ")}
                  className="p-1.5 rounded hover:bg-slate-200 dark:hover:bg-slate-800 cursor-pointer"
                >
                  <List className="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  title="Lista numerada (1. item)"
                  onClick={() => prefixLines("1. ")}
                  className="p-1.5 rounded hover:bg-slate-200 dark:hover:bg-slate-800 cursor-pointer"
                >
                  <ListOrdered className="w-3.5 h-3.5" />
                </button>
              </div>

              <button
                type="button"
                onClick={() => setShowEmojis((v) => !v)}
                className={`px-2 py-1 rounded text-xs flex items-center gap-1 cursor-pointer ${
                  showEmojis
                    ? "bg-emerald-600 text-white"
                    : "bg-slate-200 dark:bg-slate-800 hover:bg-slate-300 dark:hover:bg-slate-700"
                }`}
              >
                <Smile className="w-3.5 h-3.5" /> Emojis
              </button>
            </div>

            {showEmojis && (
              <div className="bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg p-2.5 space-y-2">
                {emojiGroups.map((g) => (
                  <div key={g.name}>
                    <div className="text-[10px] font-medium text-slate-500 dark:text-slate-400 mb-1">
                      {g.name}
                    </div>
                    <div className="flex flex-wrap gap-1">
                      {g.emojis.map((em) => (
                        <button
                          key={em}
                          type="button"
                          onClick={() => insertAroundSelection(em, "", "")}
                          className="w-7 h-7 rounded hover:bg-slate-200 dark:hover:bg-slate-800 text-base flex items-center justify-center cursor-pointer"
                        >
                          {em}
                        </button>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            )}

            <textarea
              ref={textareaRef}
              rows={8}
              value={draft.content}
              onChange={(e) => setDraft({ ...draft, content: e.target.value })}
              placeholder="Escribe tu plantilla o caption de WhatsApp aquí...&#10;Usa *negrita*, _cursiva_, listas con '-' y emojis."
              className="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg p-3 text-sm focus:outline-none focus:border-emerald-500"
            />

            <div className="flex flex-wrap gap-1.5">
              {macroButtons.map((m) => (
                <button
                  key={m.label}
                  type="button"
                  title={m.title}
                  onClick={() => insertAroundSelection(m.token, "", "")}
                  className="px-2 py-1 rounded-md bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-[11px] font-medium text-teal-700 dark:text-teal-300 cursor-pointer"
                >
                  {m.label}
                </button>
              ))}
            </div>
          </div>
        </div>
      </div>

      {/* Columna derecha: Vista previa estilo burbuja de chat WhatsApp */}
      <div className="col-span-4 flex flex-col bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-xl overflow-hidden min-h-0">
        <div className="px-3.5 py-2.5 bg-emerald-700 dark:bg-emerald-950 text-white flex items-center justify-between">
          <div>
            <div className="text-xs font-semibold">Vista Previa WhatsApp</div>
            <div className="text-[10px] text-emerald-100/80">
              Disparo rápido: {quickMenuPrefix}{draft.trigger || "trigger"}
            </div>
          </div>
          <span className="text-[10px] px-2 py-0.5 rounded-full bg-white/15">
            En vivo
          </span>
        </div>

        <div className="flex-1 overflow-y-auto p-4 bg-[#efeae2] dark:bg-[#0b141a] flex flex-col justify-end">
          <div className="ml-auto max-w-[92%] rounded-xl rounded-tr-none bg-[#d9fdd3] dark:bg-[#005c4b] text-slate-900 dark:text-slate-100 shadow-sm p-2.5 space-y-2">
            {draft.attachmentPath && (
              <div className="rounded-lg overflow-hidden bg-black/5 dark:bg-black/25">
                {previewUri ? (
                  <img
                    src={previewUri}
                    alt="Vista previa adjunto"
                    className="w-full max-h-48 object-cover"
                  />
                ) : (
                  <div className="p-3 flex items-center gap-2 text-xs">
                    <FileText className="w-4 h-4 shrink-0" />
                    <span className="truncate font-mono">{draft.attachmentPath}</span>
                  </div>
                )}
              </div>
            )}

            <div className="text-[13px] leading-relaxed break-words space-y-1">
              {draft.content.trim() === "" && !draft.attachmentPath && (
                <span className="italic opacity-60">
                  Tu mensaje aparecerá aquí tal como lo verá tu cliente en WhatsApp...
                </span>
              )}
              {parsedLines.map((line, i) => {
                if (line.kind === "codeblock") {
                  return (
                    <pre
                      key={i}
                      className="font-mono text-xs bg-black/10 dark:bg-black/30 rounded px-2 py-1.5 whitespace-pre-wrap"
                    >
                      {line.text}
                    </pre>
                  );
                }
                if (line.kind === "quote") {
                  return (
                    <div
                      key={i}
                      className="border-l-3 border-emerald-600 dark:border-emerald-300 pl-2 opacity-90"
                    >
                      <InlineSegments text={line.text} />
                    </div>
                  );
                }
                if (line.kind === "bullet" || line.kind === "numbered") {
                  return (
                    <div key={i} className="flex gap-1.5 pl-1">
                      <span className="font-semibold">{line.marker}</span>
                      <span>
                        <InlineSegments text={line.text} />
                      </span>
                    </div>
                  );
                }
                return (
                  <div key={i} className="min-h-[1rem]">
                    <InlineSegments text={line.text} />
                  </div>
                );
              })}
            </div>

            <div className="flex items-center justify-end gap-1 text-[10px] text-slate-600 dark:text-emerald-100/70">
              <span>10:30</span>
              <CheckCheck className="w-3.5 h-3.5 text-sky-500" />
            </div>
          </div>
        </div>

        <div className="p-3 border-t border-slate-200 dark:border-slate-800 text-[11px] text-slate-600 dark:text-slate-400">
          Escribe <code>{quickMenuPrefix}</code> en WhatsApp para abrir tu lista de respuestas rápidas y elegir con <strong>Enter</strong> o clic.
        </div>
      </div>
    </div>
  );
}

function InlineSegments({ text }: { text: string }) {
  const segs = parseWhatsAppInline(text);
  return (
    <>
      {segs.map((seg, idx) => {
        switch (seg.type) {
          case "bold":
            return <strong key={idx}>{seg.value}</strong>;
          case "italic":
            return <em key={idx}>{seg.value}</em>;
          case "strike":
            return <s key={idx}>{seg.value}</s>;
          case "mono":
            return (
              <code
                key={idx}
                className="font-mono text-xs bg-black/10 dark:bg-black/30 px-1 rounded"
              >
                {seg.value}
              </code>
            );
          case "macro":
            return (
              <span
                key={idx}
                className="inline-block text-[11px] font-medium px-1.5 py-0.2 rounded bg-teal-600/20 dark:bg-teal-400/20 text-teal-900 dark:text-teal-200"
              >
                {seg.value}
              </span>
            );
          default:
            return <span key={idx}>{seg.value}</span>;
        }
      })}
    </>
  );
}
