import type {
  Diagnostics,
  LearnedWord,
  MacroEvalResult,
  Settings,
  Snippet,
  StatusInfo,
  Wordlist,
} from "./types";

interface WailsAppAPI {
  GetStatus(): Promise<StatusInfo>;
  TogglePause(): Promise<boolean>;
  ListSnippets(): Promise<Snippet[]>;
  SaveSnippet(sn: Snippet): Promise<Snippet>;
  DeleteSnippet(id: number): Promise<void>;
  PreviewMacro(template: string): Promise<MacroEvalResult>;
  ListWordlists(): Promise<Wordlist[]>;
  SetWordlistEnabled(id: number, enabled: boolean): Promise<void>;
  DeleteWordlist(id: number): Promise<void>;
  ImportWordlistDialog(): Promise<number>;
  ImportFKPDialog(): Promise<number>;
  ListLearnedWords(): Promise<LearnedWord[]>;
  DeleteLearnedWord(word: string): Promise<void>;
  GetSettings(): Promise<Settings>;
  UpdateSettings(cfg: Settings): Promise<void>;
  ExportBackupDialog(): Promise<string>;
  ImportBackupDialog(): Promise<number>;
  PickAttachmentDialog(): Promise<string>;
  GetAttachmentPreview(relPath: string): Promise<string>;
  InstallStreamingPack(): Promise<number>;
  GetDiagnostics(): Promise<Diagnostics>;
}

declare global {
  interface Window {
    go?: {
      app?: {
        App?: WailsAppAPI;
      };
    };
    runtime?: {
      EventsOn(event: string, cb: (data: unknown) => void): () => void;
    };
  }
}

export function getBackend(): WailsAppAPI {
  const api = window.go?.app?.App;
  if (!api) {
    throw new Error("Wails backend bridge is not available");
  }
  return api;
}
