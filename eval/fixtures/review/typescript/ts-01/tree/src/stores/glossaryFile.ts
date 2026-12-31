import { readFile } from "node:fs/promises";

export async function readGlossary(path: string): Promise<string> {
  return readFile(path, "utf8");
}
