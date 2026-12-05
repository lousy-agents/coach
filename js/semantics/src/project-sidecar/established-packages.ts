import { isRelativeSpecifier } from "./resolve.js";

/** Node's built-in modules by their bare name. A bare name without the `node:` prefix is a built-in only when listed here. */
const BUILT_IN_MODULES: ReadonlySet<string> = new Set([
  "assert", "async_hooks", "buffer", "child_process", "cluster", "console", "constants", "crypto", "dgram", "diagnostics_channel",
  "dns", "domain", "events", "fs", "http", "http2", "https", "inspector", "module", "net", "os", "path", "perf_hooks", "process",
  "punycode", "querystring", "readline", "repl", "stream", "string_decoder", "sys", "timers", "tls", "trace_events", "tty", "url",
  "util", "v8", "vm", "wasi", "worker_threads", "zlib",
]);

/** The built-in modules Node publishes under a subpath of another built-in. */
const BUILT_IN_SUBPATHS: ReadonlySet<string> = new Set([
  "assert/strict", "dns/promises", "fs/promises", "inspector/promises", "path/posix", "path/win32", "readline/promises",
  "stream/consumers", "stream/promises", "stream/web", "timers/promises", "util/types",
]);

/** Prefixes that name a runtime's own module, whatever follows them. */
const RUNTIME_PREFIXES: readonly string[] = ["node:", "bun:"];

const TYPES_SCOPE = "@types/";

/** The package a bare specifier names: `left-pad/lib/x` is `left-pad`, `@acme/util/lib/x` is `@acme/util`. */
export function packageNameOf(specifier: string): string {
  const parts = specifier.split("/");
  if (specifier.startsWith("@")) return parts.slice(0, 2).join("/");
  return parts[0] ?? specifier;
}

function isBuiltInModule(specifier: string): boolean {
  if (RUNTIME_PREFIXES.some((prefix) => specifier.startsWith(prefix))) return true;
  return BUILT_IN_MODULES.has(specifier) || BUILT_IN_SUBPATHS.has(specifier);
}

/** The package a `@types/...` declaration package stands for: `@types/acme__util` is `@acme/util`, `@types/left-pad` is `left-pad`. */
function typedPackageOf(declared: string): string | undefined {
  if (!declared.startsWith(TYPES_SCOPE)) return undefined;
  const name = declared.slice(TYPES_SCOPE.length);
  return name.includes("__") ? `@${name.replace("__", "/")}` : name;
}

/** Every name a package.json declares in dependencies, devDependencies, peerDependencies or optionalDependencies. */
export function declaredDependencyNames(manifest: Record<string, unknown>): Set<string> {
  const names = new Set<string>();
  for (const field of ["dependencies", "devDependencies", "peerDependencies", "optionalDependencies"]) {
    const table = manifest[field];
    if (typeof table !== "object" || table === null || Array.isArray(table)) continue;
    for (const name of Object.keys(table)) {
      names.add(name);
      const typed = typedPackageOf(name);
      if (typed !== undefined) names.add(typed);
    }
  }
  return names;
}

/** The repo directories from the one holding `repoPath` up to the repository root, nearest first. */
function directoryChain(repoPath: string): string[] {
  const segments = repoPath.split("/").slice(0, -1);
  const chain: string[] = [];
  for (let depth = segments.length; depth > 0; depth--) chain.push(segments.slice(0, depth).join("/"));
  chain.push("");
  return chain;
}

/**
 * Whether a specifier that resolved to no file in the snapshot names a module the project establishes outside it: a runtime's
 * built-in, or a package that a package.json on the importing file's directory chain declares. A relative specifier that
 * resolved to no file establishes nothing.
 */
export function isEstablishedPackage(
  specifier: string,
  importerRepoPath: string,
  declaredByDirectory: ReadonlyMap<string, ReadonlySet<string>>,
): boolean {
  if (isRelativeSpecifier(specifier) || specifier.startsWith("/")) return false;
  if (isBuiltInModule(specifier)) return true;
  const name = packageNameOf(specifier);
  return directoryChain(importerRepoPath).some((dir) => declaredByDirectory.get(dir)?.has(name) === true);
}
