import { readdir } from "node:fs/promises";

export interface FolderEntry {
  readonly name: string;
  readonly isDirectory: boolean;
}

export async function listFolder(path: string): Promise<FolderEntry[]> {
  const entries = await readdir(path, { withFileTypes: true });
  return entries.map((entry) => ({ name: entry.name, isDirectory: entry.isDirectory() }));
}
