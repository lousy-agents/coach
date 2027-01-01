import type { Node } from "../model/document.ts";
import { readText, writeText } from "../stores/library.ts";

export async function build(templatePath: string, folder: string): Promise<string> {
  const document = JSON.parse(await readText(templatePath)) as Node;
  const path = `${folder}/document-1.json`;
  await writeText(path, `${JSON.stringify(document, null, 2)}\n`);
  return path;
}
