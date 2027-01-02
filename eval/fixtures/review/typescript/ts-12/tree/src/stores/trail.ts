import { mkdir, readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";

export const readSigns = async (path: string): Promise<unknown> => JSON.parse(await readFile(path, "utf8"));

export async function writePost(folder: string, post: number, lines: string[]): Promise<void> {
  await mkdir(folder, { recursive: true });
  await writeFile(join(folder, `post-${post}.txt`), lines.map((line) => `${line}\n`).join(""));
}
