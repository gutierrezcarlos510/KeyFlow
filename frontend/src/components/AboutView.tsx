import { useState } from "react";
import {
  Award,
  BookOpen,
  Check,
  Copy,
  Heart,
  Mail,
  Play,
  Sparkles,
  User,
} from "lucide-react";
import infosystemLogo from "../assets/infosystem-logo.jpg";
import keyflowIcon from "../assets/keyflow-icon.png";

interface Props {
  onReplayIntro: () => void;
  onGoToTutorial: () => void;
}

const CONTACT_EMAIL = "infosystem.tarija@gmail.com";

export function AboutView({ onReplayIntro, onGoToTutorial }: Props) {
  const [copied, setCopied] = useState(false);

  const handleCopyEmail = () => {
    void navigator.clipboard.writeText(CONTACT_EMAIL);
    setCopied(true);
    setTimeout(() => setCopied(false), 1800);
  };

  return (
    <div className="h-full overflow-y-auto pr-1">
      <div className="max-w-4xl mx-auto space-y-4">
        {/* Cabecera de identidad */}
        <div className="bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-2xl p-6 flex flex-col md:flex-row items-center justify-between gap-6 shadow-sm">
          <div className="flex items-center gap-4">
            <img
              src={keyflowIcon}
              alt="KeyFlow"
              className="w-16 h-16 rounded-2xl shadow-md shrink-0"
            />
            <div>
              <div className="flex items-center gap-2">
                <h2 className="text-xl font-bold tracking-tight">
                  Key<span className="text-teal-500">Flow</span>
                </h2>
                <span className="text-[11px] font-semibold px-2 py-0.5 rounded-full bg-teal-500/15 text-teal-700 dark:text-teal-300 border border-teal-500/30">
                  v1.0
                </span>
              </div>
              <p className="text-xs text-slate-600 dark:text-slate-400 mt-1">
                Productividad y respuestas rápidas para WhatsApp y escritorio Windows.
              </p>
              <div className="flex flex-wrap gap-2 mt-3">
                <button
                  onClick={onReplayIntro}
                  className="px-3 py-1.5 rounded-lg bg-teal-600 hover:bg-teal-500 text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
                >
                  <Play className="w-3.5 h-3.5" /> Reproducir intro
                </button>
                <button
                  onClick={onGoToTutorial}
                  className="px-3 py-1.5 rounded-lg bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-xs font-medium flex items-center gap-1.5 cursor-pointer"
                >
                  <BookOpen className="w-3.5 h-3.5 text-teal-500" /> Guía y Tutorial
                </button>
              </div>
            </div>
          </div>

          <div className="bg-white rounded-xl p-3 border border-slate-200 shadow-sm shrink-0">
            <img
              src={infosystemLogo}
              alt="INFOSYSTEM — Sistemas Informáticos Bolivia"
              className="h-24 w-auto object-contain"
            />
          </div>
        </div>

        {/* Creador y Dedicatoria */}
        <div className="grid grid-cols-12 gap-4">
          <div className="col-span-12 md:col-span-6 bg-white dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 rounded-2xl p-5 space-y-3">
            <div className="flex items-center gap-2 text-sm font-semibold text-teal-600 dark:text-teal-400">
              <Award className="w-4 h-4" />
              Autoría y Desarrollo
            </div>
            <div className="flex items-start gap-3 pt-1">
              <div className="w-9 h-9 rounded-lg bg-teal-500/15 flex items-center justify-center text-teal-600 dark:text-teal-300 shrink-0">
                <User className="w-4 h-4" />
              </div>
              <div>
                <div className="text-xs text-slate-500 dark:text-slate-400">
                  Creado y desarrollado por
                </div>
                <div className="text-sm font-bold text-slate-900 dark:text-slate-100">
                  Ing. Carlos Franz Gutierrez Gutierrez
                </div>
                <div className="text-xs font-medium text-amber-600 dark:text-amber-400 mt-0.5">
                  INFOSYSTEM — Sistemas Informáticos Bolivia
                </div>
              </div>
            </div>

            <div className="pt-2 border-t border-slate-100 dark:border-slate-800 text-xs text-slate-600 dark:text-slate-300 space-y-2">
              <div className="flex items-center gap-1.5 font-semibold text-slate-800 dark:text-slate-200">
                <Mail className="w-3.5 h-3.5 text-teal-500" />
                Soporte, sugerencias y mejoras
              </div>
              <p>
                Si encuentras algún problema o tienes ideas para mejorar la herramienta, escríbeme directamente:
              </p>
              <div className="flex flex-wrap items-center gap-2 pt-1">
                <code className="px-2.5 py-1.5 rounded-lg bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 text-teal-700 dark:text-teal-300 font-semibold">
                  {CONTACT_EMAIL}
                </code>
                <button
                  type="button"
                  onClick={handleCopyEmail}
                  className="px-2.5 py-1.5 rounded-lg bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 flex items-center gap-1 cursor-pointer"
                >
                  {copied ? (
                    <>
                      <Check className="w-3.5 h-3.5 text-emerald-500" /> Copiado
                    </>
                  ) : (
                    <>
                      <Copy className="w-3.5 h-3.5" /> Copiar
                    </>
                  )}
                </button>
                <a
                  href={`mailto:${CONTACT_EMAIL}?subject=KeyFlow%20-%20Soporte%20o%20Mejora`}
                  className="px-2.5 py-1.5 rounded-lg bg-teal-600 hover:bg-teal-500 text-white font-medium flex items-center gap-1"
                >
                  <Mail className="w-3.5 h-3.5" /> Enviar correo
                </a>
              </div>
            </div>
          </div>

          <div className="col-span-12 md:col-span-6 bg-gradient-to-br from-teal-50 to-emerald-50 dark:from-slate-900 dark:to-emerald-950/30 border border-teal-200/80 dark:border-teal-900/50 rounded-2xl p-5 flex flex-col justify-between space-y-4">
            <div className="space-y-3">
              <div className="flex items-center gap-2 text-sm font-semibold text-teal-700 dark:text-teal-300">
                <Heart className="w-4 h-4 text-rose-500" />
                Dedicatoria y Propósito
              </div>
              <p className="text-xs leading-relaxed text-slate-700 dark:text-slate-300">
                Dedicado primeramente a <strong>Dios</strong>, por darme la vida, el conocimiento, la sabiduría y la fortaleza para diseñar y construir esta aplicación.
              </p>
              <p className="text-xs leading-relaxed text-slate-700 dark:text-slate-300">
                Con el sincero deseo de que <strong>KeyFlow</strong> sea una herramienta de gran provecho, agilice el trabajo diario y ayude a muchas personas a atender mejor a sus clientes y ahorrar tiempo valioso.
              </p>
            </div>

            <div className="p-3 rounded-xl bg-white/80 dark:bg-slate-950/60 border border-teal-200/60 dark:border-slate-800 text-[11px] text-slate-600 dark:text-slate-400 flex items-center gap-2">
              <Sparkles className="w-4 h-4 text-teal-500 shrink-0" />
              <span>
                Hecho en Bolivia con Go, Win32 nativo, Wails v2 y SQLite — 100% local y privado.
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
