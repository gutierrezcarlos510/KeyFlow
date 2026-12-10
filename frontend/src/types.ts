export interface Snippet {
  id: number;
  trigger: string;
  description: string;
  category: string;
  content: string;
  options: string[];
  triggerMode: "separator" | "immediate";
  caseMode: "smart" | "exact" | "insensitive";
  appFilterMode: "all" | "allow" | "deny";
  appFilterList: string[];
  enabled: boolean;
  usageCount: number;
  updatedAt: string;
  attachmentPath: string;
  attachmentAnyApp: boolean;
  autoSendEnter: boolean;
}

export interface Wordlist {
  id: number;
  name: string;
  language: string;
  enabled: boolean;
  priority: number;
  wordCount: number;
}

export interface LearnedWord {
  word: string;
  frequency: number;
  lastUsedAt: string;
}

export interface Settings {
  expanderEnabled: boolean;
  delimiters: string;
  triggerOnSpace: boolean;
  triggerOnTab: boolean;
  triggerOnEnter: boolean;
  keepDelimiter: boolean;
  clipboardThreshold: number;
  keyDelayMs: number;
  pasteDelayMs: number;
  autoCompleteEnabled: boolean;
  minPrefixLength: number;
  maxSuggestions: number;
  acceptTab: boolean;
  acceptEnter: boolean;
  acceptNumbers: boolean;
  appendSpaceOnAccept: boolean;
  normalizeAccents: boolean;
  learnEnabled: boolean;
  learnMinLength: number;
  learnThreshold: number;
  pauseHotkey: string;
  theme: "dark" | "light";
  startWithWindows: boolean;
  quickMenuEnabled: boolean;
  quickMenuPrefix: string;
  quickMenuCategoryFilter: boolean;
  attachmentCaptionDelayMs: number;
}

export interface Diagnostics {
  lastProcess: string;
  lastWindowTitle: string;
  lastCaretMethod: string;
  lastCaretX: number;
  lastCaretY: number;
  lastAction: string;
  hookActive: boolean;
}

export interface StatusInfo {
  paused: boolean;
  portable: boolean;
  startedMinimized: boolean;
  dataDir: string;
  snippetCount: number;
  wordlistCount: number;
  learnedCount: number;
  diagnostics: Diagnostics;
}

export interface MacroEvalResult {
  Text: string;
  CursorBack: number;
  Options: string[] | null;
}
