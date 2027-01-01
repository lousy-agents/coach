import { mkdir, readdir, readFile, writeFile } from "node:fs/promises";

export async function readEventFile(path: string): Promise<string> {
  return readFile(path, "utf8");
}

// namesIn gives what the folder holds, or null when there is no such folder.
export async function namesIn(folder: string): Promise<string[] | null> {
  try {
    return await readdir(folder);
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === "ENOENT") return null;
    throw error;
  }
}

export async function makeFolder(folder: string): Promise<void> {
  await mkdir(folder, { recursive: true });
}

export async function writeInFolder(folder: string, name: string, text: string): Promise<void> {
  await writeFile(`${folder}/${name}`, text);
}
