import { readFile } from "node:fs/promises";

export async function bookListText(path: string): Promise<string> {
  return (await readFile(path)).toString("utf8");
}
