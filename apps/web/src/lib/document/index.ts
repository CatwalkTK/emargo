import {
  ACCEPTED_FILE_TYPES,
  MAX_FILE_BYTES,
  MAX_TEXT_LENGTH,
  SUPPORTED_FORMATS_LABEL,
} from "./constants";
import {
  detectFormat,
  formatDisplayName,
  isSupportedFile,
  unsupportedFormatMessage,
  type DocumentFormat,
} from "./detectFormat";
import { extractDocx } from "./extractors/docx";
import { extractOdt } from "./extractors/opendocument";
import { extractPdf } from "./extractors/pdf";
import { extractPresentation } from "./extractors/presentation";
import { extractSpreadsheet } from "./extractors/spreadsheet";
import { readFileAsText } from "./extractors/text";

export {
  ACCEPTED_FILE_TYPES,
  MAX_FILE_BYTES,
  MAX_TEXT_LENGTH,
  SUPPORTED_FORMATS_LABEL,
  detectFormat,
  formatDisplayName,
  isSupportedFile,
  type DocumentFormat,
};

function normalizeExtracted(text: string): string {
  return text.replace(/\r\n/g, "\n").replace(/\n{3,}/g, "\n\n").trim();
}

function validateExtracted(text: string): string {
  const normalized = normalizeExtracted(text);
  if (!normalized) {
    throw new Error("ファイルからテキストを取得できませんでした");
  }
  if (normalized.length > MAX_TEXT_LENGTH) {
    throw new Error(
      `抽出テキストが${MAX_TEXT_LENGTH.toLocaleString()}文字を超えています。短く分けるか、貼り付けモードで一部だけ貼ってください`
    );
  }
  return normalized;
}

async function extractByFormat(file: File, format: DocumentFormat): Promise<string> {
  switch (format) {
    case "text":
    case "markdown":
      return readFileAsText(file);
    case "pdf":
      return extractPdf(file);
    case "docx":
      return extractDocx(file);
    case "spreadsheet":
      return extractSpreadsheet(file);
    case "presentation":
      return extractPresentation(file);
    case "odt":
      return extractOdt(file);
  }
}

export async function extractFileText(file: File): Promise<string> {
  if (file.size > MAX_FILE_BYTES) {
    throw new Error("ファイルサイズは5MB以下にしてください");
  }

  const legacyMsg = unsupportedFormatMessage(file);
  if (legacyMsg) throw new Error(legacyMsg);

  const format = detectFormat(file);
  if (!format) {
    throw new Error(
      `対応していない形式です。${SUPPORTED_FORMATS_LABEL}（最大5MB）`
    );
  }

  const raw = await extractByFormat(file, format);
  return validateExtracted(raw);
}

export function getFileFormatInfo(file: File): { format: DocumentFormat; label: string } | null {
  const format = detectFormat(file);
  if (!format) return null;
  return { format, label: formatDisplayName(format) };
}
