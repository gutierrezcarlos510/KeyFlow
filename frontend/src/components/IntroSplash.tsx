import { useEffect } from "react";
import keyflowIcon from "../assets/keyflow-icon.png";

interface Props {
  onDone: () => void;
}

export function IntroSplash({ onDone }: Props) {
  useEffect(() => {
    const timer = setTimeout(onDone, 1850);
    return () => clearTimeout(timer);
  }, [onDone]);

  return (
    <div
      onClick={onDone}
      className="fixed inset-0 z-50 flex flex-col items-center justify-center bg-slate-100/98 dark:bg-slate-950/98 backdrop-blur-md select-none cursor-pointer"
    >
      <div className="relative flex flex-col items-center text-center px-6">
        <div className="relative animate-keyflow-pop">
          <div className="absolute -inset-3 rounded-3xl bg-teal-400/25 blur-xl animate-pulse" />
          <img
            src={keyflowIcon}
            alt="KeyFlow"
            className="relative w-24 h-24 rounded-2xl shadow-2xl"
          />
        </div>

        <div className="mt-5 space-y-1.5 animate-keyflow-fade-up">
          <h1 className="text-2xl font-bold tracking-tight text-slate-900 dark:text-white">
            Key<span className="text-teal-500">Flow</span>
          </h1>
          <p className="text-xs text-slate-600 dark:text-slate-400">
            Text Expander & Auto Complete para Windows
          </p>
          <p className="text-[11px] font-medium text-teal-600 dark:text-teal-400 pt-1">
            por INFOSYSTEM — Sistemas Informáticos Bolivia
          </p>
        </div>

        <div className="w-48 h-1 rounded-full bg-slate-200 dark:bg-slate-800 overflow-hidden mt-6">
          <div className="h-full bg-gradient-to-r from-teal-500 to-emerald-400 animate-keyflow-progress" />
        </div>

        <button
          type="button"
          onClick={(e) => {
            e.stopPropagation();
            onDone();
          }}
          className="mt-4 text-[11px] text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200 underline cursor-pointer"
        >
          Saltar intro
        </button>
      </div>
    </div>
  );
}
