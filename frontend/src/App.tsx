import { useCallback, useEffect, useState } from "react";
import {
  Keyboard,
  BookOpen,
  Settings as SettingsIcon,
  Pause,
  Play,
  MessageSquarePlus,
  HelpCircle,
  Sun,
  Moon,
  Award,
} from "lucide-react";
import keyflowIcon from "./assets/keyflow-icon.png";
import { getBackend } from "./api";
import { AboutView } from "./components/AboutView";
import { AutoCompleteView } from "./components/AutoCompleteView";
import { IntroSplash } from "./components/IntroSplash";
import { SettingsView } from "./components/SettingsView";
import { SnippetsView } from "./components/SnippetsView";
import { TutorialView } from "./components/TutorialView";
import { WhatsAppBuilderView } from "./components/WhatsAppBuilderView";
import type { LearnedWord, Settings, Snippet, StatusInfo, Wordlist } from "./types";

type Tab = "whatsapp" | "expander" | "autocomplete" | "settings" | "tutorial" | "about";

export function App() {
  const [tab, setTab] = useState<Tab>("whatsapp");
  const [status, setStatus] = useState<StatusInfo | null>(null);
  const [snippets, setSnippets] = useState<Snippet[]>([]);
  const [wordlists, setWordlists] = useState<Wordlist[]>([]);
  const [learnedWords, setLearnedWords] = useState<LearnedWord[]>([]);
  const [settings, setSettings] = useState<Settings | null>(null);
  const [showIntro, setShowIntro] = useState<boolean | null>(null);
  const [toast, setToast] = useState<string>("");

  const notify = useCallback((msg: string) => {
    setToast(msg);
    setTimeout(() => setToast((cur) => (cur === msg ? "" : cur)), 3500);
  }, []);

  const refreshAll = useCallback(async () => {
    const api = getBackend();
    const [st, sn, wl, lw, cfg] = await Promise.all([
      api.GetStatus(),
      api.ListSnippets(),
      api.ListWordlists(),
      api.ListLearnedWords(),
      api.GetSettings(),
    ]);
    setStatus(st);
    setSnippets(sn ?? []);
    setWordlists(wl ?? []);
    setLearnedWords(lw ?? []);
    setSettings(cfg);
    setShowIntro((cur) => (cur === null ? !st.startedMinimized : cur));
  }, []);

  useEffect(() => {
    const isDark = (settings?.theme ?? "dark") === "dark";
    document.documentElement.classList.toggle("dark", isDark);
  }, [settings?.theme]);

  useEffect(() => {
    void refreshAll();
    const timer = setInterval(async () => {
      try {
        const st = await getBackend().GetStatus();
        setStatus(st);
      } catch {
        // ignore transient startup
      }
    }, 1500);

    const off = window.runtime?.EventsOn("keyflow:status-changed", () => {
      void refreshAll();
    });
    return () => {
      clearInterval(timer);
      off?.();
    };
  }, [refreshAll]);

  const handleSaveSettings = async (next: Settings) => {
    setSettings(next);
    try {
      await getBackend().UpdateSettings(next);
    } catch (e) {
      notify(`Error guardando ajustes: ${String(e)}`);
    }
  };

  const handleToggleTheme = () => {
    if (!settings) return;
    const nextTheme: Settings["theme"] =
      settings.theme === "dark" ? "light" : "dark";
    void handleSaveSettings({ ...settings, theme: nextTheme });
  };

  const handleTogglePause = async () => {
    try {
      await getBackend().TogglePause();
      await refreshAll();
    } catch (e) {
      notify(`Error cambiando pausa: ${String(e)}`);
    }
  };

  if (!status || !settings) {
    return (
      <div className="h-screen flex items-center justify-center bg-slate-100 dark:bg-slate-950 text-slate-500 dark:text-slate-400 text-sm">
        Iniciando KeyFlow...
      </div>
    );
  }

  const isDark = settings.theme === "dark";

  return (
    <div className="h-screen flex flex-col bg-slate-100 text-slate-900 dark:bg-slate-950 dark:text-slate-100 select-none transition-colors">
      {showIntro && <IntroSplash onDone={() => setShowIntro(false)} />}
      {/* Header */}
      <header className="px-4 py-2.5 border-b border-slate-200 dark:border-slate-800/90 flex items-center justify-between gap-2 bg-white/90 dark:bg-slate-900/60">
        {/* Esquina superior izquierda: Switch Dark/Light + Logo */}
        <div className="flex items-center gap-2.5">
          <button
            onClick={handleToggleTheme}
            title={isDark ? "Cambiar a tema claro" : "Cambiar a tema oscuro"}
            aria-label="Cambiar tema claro/oscuro"
            className="p-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-amber-500 dark:text-teal-300 transition-colors cursor-pointer"
          >
            {isDark ? <Sun className="w-4 h-4" /> : <Moon className="w-4 h-4" />}
          </button>

          <img
            src={keyflowIcon}
            alt="KeyFlow"
            className="w-8 h-8 rounded-lg shadow-sm"
          />
          <div>
            <h1 className="text-sm font-semibold leading-tight">KeyFlow</h1>
            <p className="text-[11px] text-slate-500 dark:text-slate-400">
              {status.snippetCount} triggers · {status.learnedCount} aprendidas
            </p>
          </div>
        </div>

        <nav className="flex items-center gap-1 bg-slate-100 dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-lg p-1">
          <button
            onClick={() => setTab("whatsapp")}
            className={`px-2.5 py-1.5 rounded-md text-xs font-medium flex items-center gap-1.5 cursor-pointer ${
              tab === "whatsapp"
                ? "bg-emerald-600 text-white shadow-sm"
                : "text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200"
            }`}
          >
            <MessageSquarePlus className="w-3.5 h-3.5" /> WhatsApp
          </button>
          <button
            onClick={() => setTab("expander")}
            className={`px-2.5 py-1.5 rounded-md text-xs font-medium flex items-center gap-1.5 cursor-pointer ${
              tab === "expander"
                ? "bg-teal-600 text-white"
                : "text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200"
            }`}
          >
            <Keyboard className="w-3.5 h-3.5" /> Text Expander
          </button>
          <button
            onClick={() => setTab("autocomplete")}
            className={`px-2.5 py-1.5 rounded-md text-xs font-medium flex items-center gap-1.5 cursor-pointer ${
              tab === "autocomplete"
                ? "bg-teal-600 text-white"
                : "text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200"
            }`}
          >
            <BookOpen className="w-3.5 h-3.5" /> Auto Complete
          </button>
          <button
            onClick={() => setTab("settings")}
            className={`px-2.5 py-1.5 rounded-md text-xs font-medium flex items-center gap-1.5 cursor-pointer ${
              tab === "settings"
                ? "bg-teal-600 text-white"
                : "text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200"
            }`}
          >
            <SettingsIcon className="w-3.5 h-3.5" /> Ajustes
          </button>
          <button
            onClick={() => setTab("tutorial")}
            className={`px-2.5 py-1.5 rounded-md text-xs font-medium flex items-center gap-1.5 cursor-pointer ${
              tab === "tutorial"
                ? "bg-teal-600 text-white"
                : "text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200"
            }`}
          >
            <HelpCircle className="w-3.5 h-3.5" /> Guía y Tutorial
          </button>
          <button
            onClick={() => setTab("about")}
            className={`px-2.5 py-1.5 rounded-md text-xs font-medium flex items-center gap-1.5 cursor-pointer ${
              tab === "about"
                ? "bg-teal-600 text-white"
                : "text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200"
            }`}
          >
            <Award className="w-3.5 h-3.5" /> Acerca de...
          </button>
        </nav>

        <button
          onClick={handleTogglePause}
          className={`px-3 py-1.5 rounded-lg text-xs font-medium flex items-center gap-1.5 border cursor-pointer ${
            status.paused
              ? "bg-amber-500/15 border-amber-500/40 text-amber-700 dark:text-amber-300"
              : "bg-emerald-500/15 border-emerald-500/40 text-emerald-700 dark:text-emerald-300"
          }`}
        >
          {status.paused ? (
            <>
              <Play className="w-3.5 h-3.5" /> Pausado ({settings.pauseHotkey})
            </>
          ) : (
            <>
              <Pause className="w-3.5 h-3.5" /> Activo ({settings.pauseHotkey})
            </>
          )}
        </button>
      </header>

      {/* Main */}
      <main className="flex-1 p-4 min-h-0 overflow-hidden">
        {tab === "whatsapp" && (
          <WhatsAppBuilderView
            snippets={snippets}
            quickMenuPrefix={settings.quickMenuPrefix || ".."}
            onRefresh={refreshAll}
            onNotify={notify}
          />
        )}
        {tab === "expander" && (
          <SnippetsView
            snippets={snippets}
            onRefresh={refreshAll}
            onNotify={notify}
          />
        )}
        {tab === "autocomplete" && (
          <AutoCompleteView
            settings={settings}
            wordlists={wordlists}
            learnedWords={learnedWords}
            onSaveSettings={handleSaveSettings}
            onRefresh={refreshAll}
            onNotify={notify}
          />
        )}
        {tab === "settings" && (
          <SettingsView
            settings={settings}
            status={status}
            onSaveSettings={handleSaveSettings}
            onRefresh={refreshAll}
            onNotify={notify}
          />
        )}
        {tab === "tutorial" && (
          <TutorialView
            quickMenuPrefix={settings.quickMenuPrefix || ".."}
            onRefresh={refreshAll}
            onGoToWhatsApp={() => setTab("whatsapp")}
            onNotify={notify}
          />
        )}
        {tab === "about" && (
          <AboutView
            onReplayIntro={() => setShowIntro(true)}
            onGoToTutorial={() => setTab("tutorial")}
          />
        )}
      </main>

      {toast && (
        <div className="fixed bottom-4 right-4 bg-white dark:bg-slate-800 border border-teal-500/40 text-slate-900 dark:text-slate-100 text-xs px-3.5 py-2 rounded-lg shadow-lg">
          {toast}
        </div>
      )}
    </div>
  );
}

export default App;
