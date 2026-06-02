import JSZip from "jszip";

function textFromOfficeXml(xml: string): string {
  const doc = new DOMParser().parseFromString(xml, "application/xml");
  const runs = doc.getElementsByTagName("a:t");
  if (runs.length > 0) {
    return Array.from(runs)
      .map((node) => node.textContent ?? "")
      .join("");
  }
  return "";
}

export async function extractPresentation(file: File): Promise<string> {
  const zip = await JSZip.loadAsync(await file.arrayBuffer());
  const slidePaths = Object.keys(zip.files)
    .filter((path) => /^ppt\/slides\/slide\d+\.xml$/i.test(path))
    .sort((a, b) => {
      const na = Number.parseInt(/slide(\d+)/i.exec(a)?.[1] ?? "0", 10);
      const nb = Number.parseInt(/slide(\d+)/i.exec(b)?.[1] ?? "0", 10);
      return na - nb;
    });

  const slides: string[] = [];
  for (const path of slidePaths) {
    const entry = zip.file(path);
    if (!entry) continue;
    const xml = await entry.async("text");
    const body = textFromOfficeXml(xml).trim();
    const slideNo = /slide(\d+)/i.exec(path)?.[1] ?? String(slides.length + 1);
    slides.push(`--- スライド ${slideNo} ---\n${body || "（テキストなし）"}`);
  }

  const notesPaths = Object.keys(zip.files).filter((path) =>
    /^ppt\/notesSlides\/notesSlide\d+\.xml$/i.test(path)
  );
  if (notesPaths.length > 0 && slides.length > 0) {
    const noteTexts: string[] = [];
    for (const path of notesPaths.sort()) {
      const entry = zip.file(path);
      if (!entry) continue;
      const xml = await entry.async("text");
      const body = textFromOfficeXml(xml).trim();
      if (body) noteTexts.push(body);
    }
    if (noteTexts.length > 0) {
      slides.push(`--- ノート ---\n${noteTexts.join("\n")}`);
    }
  }

  return slides.join("\n\n");
}
