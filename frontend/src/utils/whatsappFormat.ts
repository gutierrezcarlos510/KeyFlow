export type WaLineKind = "text" | "quote" | "bullet" | "numbered" | "codeblock";

export interface WaLine {
  kind: WaLineKind;
  text: string;
  marker?: string;
}

export interface WaInlineSegment {
  type: "text" | "bold" | "italic" | "strike" | "mono" | "macro";
  value: string;
}

/**
 * Parses WhatsApp message lines into structured blocks (quotes, bullet/numbered lists,
 * fenced code blocks, and regular paragraphs) for live chat-bubble rendering.
 */
export function parseWhatsAppLines(raw: string): WaLine[] {
  const normalized = raw.replace(/\r\n/g, "\n");
  const lines = normalized.split("\n");
  const out: WaLine[] = [];

  let inCodeFence = false;
  let fenceBuffer: string[] = [];

  for (const line of lines) {
    if (line.trim().startsWith("```") && line.trim().length === 3) {
      if (!inCodeFence) {
        inCodeFence = true;
        fenceBuffer = [];
      } else {
        out.push({ kind: "codeblock", text: fenceBuffer.join("\n") });
        inCodeFence = false;
        fenceBuffer = [];
      }
      continue;
    }

    if (inCodeFence) {
      fenceBuffer.push(line);
      continue;
    }

    // Single-line ```text``` monospace block
    const inlineBlock = /^\s*```(.+?)```\s*$/.exec(line);
    if (inlineBlock) {
      out.push({ kind: "codeblock", text: inlineBlock[1] });
      continue;
    }

    if (line.startsWith("> ")) {
      out.push({ kind: "quote", text: line.slice(2) });
      continue;
    }

    const bullet = /^[-*]\s+(.+)$/.exec(line);
    if (bullet) {
      out.push({ kind: "bullet", text: bullet[1], marker: "•" });
      continue;
    }

    const numbered = /^(\d+\.)\s+(.+)$/.exec(line);
    if (numbered) {
      out.push({ kind: "numbered", text: numbered[2], marker: numbered[1] });
      continue;
    }

    out.push({ kind: "text", text: line });
  }

  if (inCodeFence && fenceBuffer.length > 0) {
    out.push({ kind: "codeblock", text: fenceBuffer.join("\n") });
  }

  return out;
}

/**
 * Splits a single WhatsApp line into inline styled segments (*bold*, _italic_,
 * ~strike~, `mono`, ```mono```, and KeyFlow {{macros}}).
 */
export function parseWhatsAppInline(text: string): WaInlineSegment[] {
  const tokenRe =
    /(\{\{[a-zA-Z]+(?::[^}]*)?\}\}|```[^`]+```|`[^`]+`|\*[^*\n]+\*|_[^_\n]+_|~[^~\n]+~)/g;
  const out: WaInlineSegment[] = [];
  let last = 0;
  let match: RegExpExecArray | null;

  while ((match = tokenRe.exec(text)) !== null) {
    if (match.index > last) {
      out.push({ type: "text", value: text.slice(last, match.index) });
    }
    const tok = match[0];
    if (tok.startsWith("{{") && tok.endsWith("}}")) {
      out.push({ type: "macro", value: formatMacroBadge(tok) });
    } else if (tok.startsWith("```") && tok.endsWith("```")) {
      out.push({ type: "mono", value: tok.slice(3, -3) });
    } else if (tok.startsWith("`") && tok.endsWith("`")) {
      out.push({ type: "mono", value: tok.slice(1, -1) });
    } else if (tok.startsWith("*") && tok.endsWith("*")) {
      out.push({ type: "bold", value: tok.slice(1, -1) });
    } else if (tok.startsWith("_") && tok.endsWith("_")) {
      out.push({ type: "italic", value: tok.slice(1, -1) });
    } else if (tok.startsWith("~") && tok.endsWith("~")) {
      out.push({ type: "strike", value: tok.slice(1, -1) });
    } else {
      out.push({ type: "text", value: tok });
    }
    last = match.index + tok.length;
  }

  if (last < text.length) {
    out.push({ type: "text", value: text.slice(last) });
  }
  return out;
}

function formatMacroBadge(tok: string): string {
  const inner = tok.slice(2, -2);
  const [name, arg] = inner.split(":", 2);
  switch (name.toLowerCase()) {
    case "date":
      return `📅 Fecha (${arg || "YYYY-MM-DD"})`;
    case "time":
      return `🕒 Hora (${arg || "HH:mm"})`;
    case "clipboard":
      return "📋 Portapapeles";
    case "cursor":
      return "| Cursor aquí";
    case "select":
      return `▾ Elegir: ${arg || "opciones"}`;
    default:
      return tok;
  }
}
