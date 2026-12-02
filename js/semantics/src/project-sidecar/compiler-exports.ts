import { realpath } from "node:fs/promises";
import { sep } from "node:path";
import { fileURLToPath } from "node:url";

import { CompilerLoadError } from "./compiler-load-error.js";
import { describeErrorWithoutPaths } from "./describe-error.js";

export function resolveExportURL(pkg: Record<string, unknown>, rootURL: URL, subpath: string): URL {
  const exportsField = pkg.exports;
  const mapped =
    exportsField !== null && typeof exportsField === "object" ? (exportsField as Record<string, unknown>)[subpath] : undefined;
  const relative = typeof mapped === "string" ? mapped : pickConditionalExport(mapped);
  if (!relative) {
    throw new CompilerLoadError(`resolved TypeScript compiler does not declare a "${subpath}" export (required unstable API)`);
  }
  if (!isPackageTarget(relative)) {
    throw new CompilerLoadError(`the resolved TypeScript compiler's "${subpath}" export does not name a file inside its package`);
  }
  return new URL(relative, rootURL);
}

/**
 * Node's rule for the target of an exports entry: it starts with "./" and no segment after that is empty, ".", ".." or
 * "node_modules", so it can only name a file under the package. Anything else is read as a path out of it.
 */
function isPackageTarget(target: string): boolean {
  // A URL parser drops these, so a segment spelled with one of them in it is read as the segment without it.
  const written = target.replace(/[\t\n\r]/g, "");
  if (!written.startsWith("./") || written.includes("%")) return false;
  return !written
    .slice(2)
    .split(/[\\/]/)
    .some((segment) => segment === "" || segment === "." || segment === ".." || segment.toLowerCase() === "node_modules");
}

/**
 * Every module this loads is a file whose real path, after every link, is under the real directory of the compiler package, so
 * a link inside the package cannot make an export name a file somewhere else.
 */
export async function requireInsidePackage(rootURL: URL, targets: readonly URL[]): Promise<void> {
  const root = await realpath(fileURLToPath(rootURL));
  for (const target of targets) {
    let real: string;
    try {
      real = await realpath(fileURLToPath(target));
    } catch (err) {
      // A target that is not there loads nothing, and is reported by the load that fails on it.
      if ((err as NodeJS.ErrnoException).code === "ENOENT") continue;
      throw new CompilerLoadError(`could not resolve a module of the resolved TypeScript compiler: ${describeErrorWithoutPaths(err)}`);
    }
    if (real !== root && !real.startsWith(root + sep)) {
      throw new CompilerLoadError("a module of the resolved TypeScript compiler is not a file inside its package");
    }
  }
}

function pickConditionalExport(mapped: unknown): string | undefined {
  if (mapped === null || typeof mapped !== "object") return undefined;
  const record = mapped as Record<string, unknown>;
  for (const key of ["node", "import", "default"]) {
    const value = record[key];
    if (typeof value === "string") return value;
  }
  return undefined;
}


/**
 * Every target of the package's "imports" field, at any depth of conditions and fallbacks, is a file under the package. An imports
 * target may name another package, which Node then looks for in node_modules, so one that does not start with "./" is refused.
 */
export function requirePackageImports(pkg: Record<string, unknown>): void {
  if (importTargets(pkg.imports).some((target) => !isPackageTarget(target))) {
    throw new CompilerLoadError("the resolved TypeScript compiler's imports do not name only files inside its package");
  }
}

function importTargets(value: unknown): string[] {
  if (typeof value === "string") return [value];
  if (Array.isArray(value)) return value.flatMap(importTargets);
  if (value !== null && typeof value === "object") return Object.values(value).flatMap(importTargets);
  return [];
}
