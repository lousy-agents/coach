import { join } from "node:path";
import { listFolder } from "../stores/folderList.ts";

export const NOTE_SUFFIX = ".trail.md";

export async function findNotes(folder: string): Promise<string[]> {
  const notes: string[] = [];
  for (const entry of await listFolder(folder)) {
    const path = join(folder, entry.name);
    if (entry.isDirectory) notes.push(...(await findNotes(path)));
    else if (entry.name.endsWith(NOTE_SUFFIX)) notes.push(path);
  }
  return notes;
}
