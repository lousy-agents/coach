import { readdir, readFile, stat } from "node:fs/promises";
import { join } from "node:path";

const LARGEST = 64 * 1024;

export async function recordFiles(folder: string): Promise<string[]> {
  const names = await readdir(folder);
  return names.filter((name) => name.endsWith(".json")).sort();
}

export async function recordText(folder: string, file: string): Promise<string> {
  const { size } = await stat(join(folder, file));
  if (size > LARGEST) throw new Error(`${file} is over 64 KiB`);
  return readFile(join(folder, file), "utf8");
}
