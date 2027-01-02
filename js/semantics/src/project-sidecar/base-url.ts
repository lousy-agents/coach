/**
 * TypeScript 7 removed `baseUrl`: its checker resolves `paths` against the declaring config's directory and no bare
 * specifier against anything else. A project that declares it builds on TypeScript 5 or 6, where it still works, so
 * the compiler here reads a copy of each such config rewritten as TypeScript's own migration advises: every `paths`
 * target anchored on `baseUrl`, and `baseUrl` itself tried after the targets. The repository's files are not changed.
 */
import { posix } from "node:path";

import type { Project } from "typescript/unstable/sync";

import { parseJsonc } from "./jsonc.js";
import type { ProjectFile } from "./protocol.js";
import { VIRTUAL_ROOT, type ProjectSnapshot } from "./vfs.js";

/** What one opened config declared, as the compiler resolved it through `extends`. */
export interface BaseUrl {
  /** Repository path of the opened config. */
  config: string;
  /** Virtual directory `baseUrl` names; undefined when Coach could not apply it. */
  directory?: string;
}

export interface BaseUrlMigration {
  /** The files to open in place of the request's, or undefined when no config declares `baseUrl`. */
  files?: ProjectFile[];
  /** Keyed by the project's config file name. */
  declared: ReadonlyMap<string, BaseUrl>;
}

export function migrateBaseUrl(projects: readonly Project[], files: readonly ProjectFile[], snapshot: ProjectSnapshot): BaseUrlMigration {
  const contents = new Map(files.map((f) => [f.path, f.content_b64] as const));
  const declared = new Map<string, BaseUrl>();
  const rewritten = new Map<string, string>();
  for (const project of projects) {
    const { baseUrl, paths } = project.compilerOptions as { baseUrl?: unknown; paths?: Record<string, readonly string[]> };
    const config = snapshot.toRepoPath(project.configFileName);
    if (typeof baseUrl !== "string" || baseUrl === "" || config === undefined) continue;
    const directory = posix.normalize(baseUrl).replace(/\/$/, "");
    const inside = directory === VIRTUAL_ROOT || directory.startsWith(`${VIRTUAL_ROOT}/`);
    const text = inside ? rewrite(contents.get(config), posix.dirname(`${VIRTUAL_ROOT}/${config}`), directory, paths) : undefined;
    declared.set(project.configFileName, { config, directory: text === undefined ? undefined : directory });
    if (text !== undefined) rewritten.set(config, text);
  }
  if (rewritten.size === 0) return { declared };
  return { declared, files: files.map((f) => replaced(f, rewritten)) };
}

function replaced(file: ProjectFile, rewritten: ReadonlyMap<string, string>): ProjectFile {
  const text = rewritten.get(file.path);
  return text === undefined ? file : { ...file, content_b64: Buffer.from(text, "utf8").toString("base64") };
}

function rewrite(
  content: string | undefined,
  configDirectory: string,
  baseDirectory: string,
  paths: Readonly<Record<string, readonly string[]>> = {},
): string | undefined {
  const parsed = content === undefined ? undefined : parseJsonc(Buffer.from(content, "base64").toString("utf8"));
  if (parsed === undefined) return undefined;
  const anchored = (target: string): string => {
    const relative = posix.relative(configDirectory, posix.resolve(baseDirectory, target));
    return relative.startsWith("../") ? relative : `./${relative}`;
  };
  // TypeScript 5 falls back to baseUrl when every target of the matching pattern misses, so the pattern itself is the
  // last target; "*" does the same for a specifier no pattern matches.
  const migrated = Object.fromEntries(
    Object.entries({ "*": [], ...paths }).map(([pattern, targets]) => [pattern, [...new Set([...targets, pattern].map(anchored))]]),
  );
  return JSON.stringify({ ...parsed, compilerOptions: { ...(parsed.compilerOptions as object | undefined), paths: migrated } });
}
