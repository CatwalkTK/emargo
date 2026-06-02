import JSZip from "jszip";

function textFromOdtXml(xml: string): string {
  const doc = new DOMParser().parseFromString(xml, "application/xml");
  const blocks = [
    ...doc.getElementsByTagName("text:h"),
    ...doc.getElementsByTagName("text:p"),
    ...doc.getElementsByTagName("text:span"),
  ];
  const lines: string[] = [];
  for (const node of blocks) {
    const line = (node.textContent ?? "").trim();
    if (line) lines.push(line);
  }
  return [...new Set(lines)].join("\n");
}

export async function extractOdt(file: File): Promise<string> {
  const zip = await JSZip.loadAsync(await file.arrayBuffer());
  const content = zip.file("content.xml");
  if (!content) {
    throw new Error("OpenDocument ファイルの内容を読み取れませんでした");
  }
  return textFromOdtXml(await content.async("text"));
}
