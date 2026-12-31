import { readdir, readFile } from "node:fs/promises";
import { join } from "node:path";

// report ends the process with 0 when the problem is absent, 1 when it is present, and 2 when that cannot be decided.
export async function report(absent: () => Promise<boolean>): Promise<never> {
  process.on("unhandledRejection", () => {});
  try {
    process.exit((await absent()) ? 0 : 1);
  } catch (error) {
    console.error(error);
    process.exit(2);
  }
}

// commandsAvoidStores says whether no file of the entry layer imports the data layer.
export async function commandsAvoidStores(): Promise<boolean> {
  const files = (await readdir("src/commands", { recursive: true })).filter((name) => name.endsWith(".ts"));
  if (files.length === 0) throw new Error("src/commands holds no source");
  for (const name of files) {
    const source = await readFile(join("src/commands", name), "utf8");
    const specifiers = source.matchAll(/(?:\bfrom|\bimport)\s*\(?\s*["']([^"']+)["']/g);
    for (const [, specifier] of specifiers) {
      if (/(^|\/)stores\//.test(specifier ?? "")) return false;
    }
  }
  return true;
}
