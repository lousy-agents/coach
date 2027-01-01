import { access, readFile } from "node:fs/promises";
import { join } from "node:path";

export const readReadings = (folder: string): Promise<string> => readFile(join(folder, "readings.json"), "utf8");

export async function isQuiet(folder: string): Promise<boolean> {
  try {
    await access(join(folder, ".quiet"));
    return true;
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === "ENOENT") return false;
    throw error;
  }
}
