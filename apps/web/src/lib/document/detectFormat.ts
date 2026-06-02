export type DocumentFormat =
  | "text"
  | "markdown"
  | "pdf"
  | "docx"
  | "spreadsheet"
  | "presentation"
  | "odt";

const EXTENSION_MAP: Record<string, DocumentFormat> = {
  ".txt": "text",
  ".log": "text",
  ".csv": "text",
  ".json": "text",
  ".html": "text",
  ".htm": "text",
  ".xml": "text",
  ".rst": "text",
  ".tex": "text",
  ".yaml": "text",
  ".yml": "text",
  ".rtf": "text",
  ".md": "markdown",
  ".markdown": "markdown",
  ".pdf": "pdf",
  ".docx": "docx",
  ".xlsx": "spreadsheet",
  ".xls": "spreadsheet",
  ".xlsm": "spreadsheet",
  ".xlsb": "spreadsheet",
  ".pptx": "presentation",
  ".odt": "odt",
};

const MIME_MAP: Record<string, DocumentFormat> = {
  "application/pdf": "pdf",
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document": "docx",
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": "spreadsheet",
  "application/vnd.ms-excel": "spreadsheet",
  "application/vnd.openxmlformats-officedocument.presentationml.presentation":
    "presentation",
  "application/vnd.oasis.opendocument.text": "odt",
  "text/markdown": "markdown",
  "text/plain": "text",
  "text/csv": "text",
  "text/html": "text",
  "application/json": "text",
};

const UNSUPPORTED_MS_HINT: Record<string, string> = {
  ".doc": "古い Word (.doc) は .docx に変換してからアップロードしてください",
  ".ppt": "古い PowerPoint (.ppt) は .pptx に変換してからアップロードしてください",
};

export function extensionOf(name: string): string {
  const i = name.lastIndexOf(".");
  return i >= 0 ? name.slice(i).toLowerCase() : "";
}

export function detectFormat(file: File): DocumentFormat | null {
  const ext = extensionOf(file.name);
  if (ext in EXTENSION_MAP) return EXTENSION_MAP[ext];
  if (file.type in MIME_MAP) return MIME_MAP[file.type];
  if (file.type.startsWith("text/")) return "text";
  return null;
}

export function unsupportedFormatMessage(file: File): string | null {
  const ext = extensionOf(file.name);
  if (ext in UNSUPPORTED_MS_HINT) return UNSUPPORTED_MS_HINT[ext];
  return null;
}

export function formatDisplayName(format: DocumentFormat): string {
  switch (format) {
    case "text":
      return "テキスト";
    case "markdown":
      return "Markdown";
    case "pdf":
      return "PDF";
    case "docx":
      return "Word";
    case "spreadsheet":
      return "Excel";
    case "presentation":
      return "PowerPoint";
    case "odt":
      return "OpenDocument";
  }
}

export function isSupportedFile(file: File): boolean {
  if (unsupportedFormatMessage(file)) return false;
  return detectFormat(file) !== null;
}
