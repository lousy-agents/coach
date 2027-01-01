import { basename, dirnameRepo, toVirtualPath, VIRTUAL_ROOT } from "./vfs-paths.js";
import type { ProjectFile } from "./protocol.js";

export interface PackageJsonInfo {
  name: string;
  dirVirtual: string;
  exports?: unknown;
  main?: string;
}

export interface PackageMirrorTables {
  packagesByName: Map<string, PackageJsonInfo>;
  mirrorRecord: Record<string, string>;
  mirrorToOriginal: Map<string, string>;
  mirrorByLower: Map<string, string>;
}

export function mirrorInSnapshotPackages(
  files: readonly ProjectFile[],
  contentByPath: ReadonlyMap<string, string>,
): PackageMirrorTables {
  const packagesByName = new Map<string, PackageJsonInfo>();
  const mirrorRecord: Record<string, string> = {};
  const mirrorToOriginal = new Map<string, string>();
  const mirrorByLower = new Map<string, string>();

  for (const f of files) {
    if (basename(f.path) !== "package.json") continue;
    const parsed = tryParseJson(contentByPath.get(f.path) ?? "");
    if (!isRecord(parsed) || typeof parsed.name !== "string" || parsed.name === "") continue;

    const name = parsed.name;
    const dirRepo = dirnameRepo(f.path);
    packagesByName.set(name, {
      name,
      dirVirtual: toVirtualPath(dirRepo),
      exports: parsed.exports,
      main: typeof parsed.main === "string" ? parsed.main : undefined,
    });

    const tree = packageMirrorEntries(name, dirRepo, files, contentByPath);
    Object.assign(mirrorRecord, tree.record);
    for (const [k, v] of tree.mirrorToOriginal) mirrorToOriginal.set(k, v);
    for (const [k, v] of tree.mirrorByLower) mirrorByLower.set(k, v);
  }

  return { packagesByName, mirrorRecord, mirrorToOriginal, mirrorByLower };
}

function packageMirrorEntries(
  name: string,
  dirRepo: string,
  files: readonly ProjectFile[],
  contentByPath: ReadonlyMap<string, string>,
): {
  record: Record<string, string>;
  mirrorToOriginal: Map<string, string>;
  mirrorByLower: Map<string, string>;
} {
  const record: Record<string, string> = {};
  const mirrorToOriginal = new Map<string, string>();
  const mirrorByLower = new Map<string, string>();
  const mirrorDir = `${VIRTUAL_ROOT}/node_modules/${name}`;
  const prefix = dirRepo === "" ? "" : `${dirRepo}/`;

  for (const other of files) {
    if (!fileBelongsToPackage(other.path, dirRepo, prefix)) continue;
    const suffix = other.path.slice(prefix.length);
    const mirrorPath = suffix === "" ? mirrorDir : `${mirrorDir}/${suffix}`;
    const originalVirtual = toVirtualPath(other.path);
    record[mirrorPath] = contentByPath.get(other.path) ?? "";
    mirrorToOriginal.set(mirrorPath, originalVirtual);
    mirrorByLower.set(mirrorPath.toLowerCase(), originalVirtual);
  }

  return { record, mirrorToOriginal, mirrorByLower };
}

function fileBelongsToPackage(path: string, dirRepo: string, prefix: string): boolean {
  if (dirRepo !== "" && !path.startsWith(prefix)) return false;
  if (dirRepo === "" && path.startsWith("node_modules/")) return false;
  return true;
}

export function tryParseJson(text: string): unknown {
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}

export function isRecord(v: unknown): v is Record<string, unknown> {
  return typeof v === "object" && v !== null && !Array.isArray(v);
}
