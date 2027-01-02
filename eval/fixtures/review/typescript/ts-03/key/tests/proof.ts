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

// storeIsAvoided says whether the file of the entry layer does not import the store. An import that is new in another place is not
// this problem. When the file is gone, its work went elsewhere, so every file of the layer is looked at.
export async function storeIsAvoided(file: string, store: string): Promise<boolean> {
  const present = (await readdir("src/commands", { recursive: true })).filter((name) => name.endsWith(".ts")).map((name) => join("src/commands", name));
  if (present.length === 0) throw new Error("src/commands holds no source");
  for (const path of present.includes(file) ? [file] : present) {
    const code = (await readFile(path, "utf8")).replaceAll(/^\s*\/\/.*$|\/\*[\s\S]*?\*\//gm, "");
    for (const [, specifier = ""] of code.matchAll(/(?:\bfrom|\bimport)\s*\(?\s*["']([^"']+)["']/g)) {
      if (new RegExp(`(^|/)stores/${store}(\\.ts)?$`).test(specifier)) return false;
    }
  }
  return true;
}
