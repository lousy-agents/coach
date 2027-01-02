import { readFile } from "node:fs/promises";

export const SETTINGS_FILE = "tidewater.json";

export function readText(path: string): Promise<string> {
  return readFile(path, "utf8");
}

// readSettingsText gives null when there is no settings file.
export async function readSettingsText(): Promise<string | null> {
  try {
    return await readText(SETTINGS_FILE);
  } catch (error) {
    if (error instanceof Error && "code" in error && error.code === "ENOENT") return null;
    throw error;
  }
}
