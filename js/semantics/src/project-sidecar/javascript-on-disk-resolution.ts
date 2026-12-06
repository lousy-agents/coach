import { normalizeVirtualPath } from "./resolve.js";
import { emittedToSourceExtension, isTypeScriptSourcePath } from "./source-extensions.js";
import { fromVirtualPath, toVirtualPath, type ProjectSnapshot } from "./vfs.js";

const JAVASCRIPT_EXTENSIONS = [".js", ".jsx", ".mjs", ".cjs"];
const EMITTED_EXTENSION = /\.(js|jsx|mjs|cjs)$/;
const TYPESCRIPT_WINS = "typescript";

/**
 * Resolves a relative specifier from a directory to the first-party JavaScript file it names on disk, as a bundler or Node
 * resolves a relative path: by extension and index probing alone, against the JavaScript the request names, and never under
 * node_modules. A TypeScript source the same specifier reaches wins, so ./foo.js that is foo.ts names no JavaScript, and a
 * declaration file beside the JavaScript does not hide it. The result is a repository path.
 */
export function relativeJavaScriptResolver(
  snapshot: ProjectSnapshot,
  javaScriptOnDisk: readonly string[],
): (virtualDirectory: string, specifier: string) => string | undefined {
  const onDisk = new Set(javaScriptOnDisk.filter((path) => !path.split("/").includes("node_modules")).map(toVirtualPath));
  const typeScript = new Set([...snapshot.nonMirrorVirtualPaths].filter((path) => isTypeScriptSourcePath(path) && !path.endsWith(".d.ts")));
  return (virtualDirectory, specifier) => {
    const hit = javaScriptReachedBy(normalizeVirtualPath(`${virtualDirectory}/${specifier}`), typeScript, onDisk);
    return hit === undefined ? undefined : fromVirtualPath(hit);
  };
}

function javaScriptReachedBy(base: string, typeScript: ReadonlySet<string>, onDisk: ReadonlySet<string>): string | undefined {
  if (EMITTED_EXTENSION.test(base)) {
    const sourceForms = [emittedToSourceExtension(base), base.replace(EMITTED_EXTENSION, ".tsx")];
    return sourceForms.some((form) => typeScript.has(form)) || !onDisk.has(base) ? undefined : base;
  }
  for (const stem of [base, `${base}/index`]) {
    const hit = probeStem(stem, typeScript, onDisk);
    if (hit !== undefined) return hit === TYPESCRIPT_WINS ? undefined : hit;
  }
  return undefined;
}

/**
 * What an extensionless stem names: TypeScript, which is tried first and ends the search with no JavaScript file as a
 * bundler's own extension order does, a JavaScript path, or nothing, so the next stem is tried. A path always starts with
 * a slash, so TYPESCRIPT_WINS cannot be one.
 */
function probeStem(stem: string, typeScript: ReadonlySet<string>, onDisk: ReadonlySet<string>): string | undefined {
  if (typeScript.has(`${stem}.ts`) || typeScript.has(`${stem}.tsx`)) return TYPESCRIPT_WINS;
  return JAVASCRIPT_EXTENSIONS.map((extension) => `${stem}${extension}`).find((path) => onDisk.has(path));
}
