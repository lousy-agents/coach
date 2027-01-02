import { readFile } from "node:fs/promises";

export const readList = (path: string): Promise<string> => readFile(path, "utf8");
