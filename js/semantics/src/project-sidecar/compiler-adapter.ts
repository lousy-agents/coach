import type { CompilerBundle } from "./analyze-types.js";
import { stableApiSession, unstableApiSession } from "./compiler-session.js";
import { callbackFileSystem, type ServerFsSentinels } from "./vfs-callbacks.js";
import { confinedBy, type ConfineFileSystem } from "./vfs.js";

/** Where a compiler version keeps its API, and how its modules become the parts of a bundle that differ by version. */
export interface CompilerAdapter {
  subpaths: { sync: string; ast: string; fs: string };
  fileSystemExport: string;
  bind(api: unknown, fileSystemExport: unknown): Pick<CompilerBundle, "startSession" | "confineFileSystem">;
}

const UNSTABLE: CompilerAdapter = {
  subpaths: { sync: "./unstable/sync", ast: "./unstable/ast", fs: "./unstable/fs" },
  fileSystemExport: "createVirtualFileSystem",
  bind: (api, createVirtualFileSystem) => ({
    startSession: unstableApiSession(api as Parameters<typeof unstableApiSession>[0]),
    confineFileSystem: confinedBy(createVirtualFileSystem as Parameters<typeof confinedBy>[0]),
  }),
};

const STABLE: CompilerAdapter = {
  subpaths: { sync: "./sync", ast: "./ast", fs: "./fs" },
  fileSystemExport: "serverFS",
  bind: (api, serverFS) => ({
    startSession: stableApiSession(api as Parameters<typeof stableApiSession>[0]),
    confineFileSystem: ((record: Record<string, string>, readStandardLibrary: (fileName: string) => string | null) =>
      callbackFileSystem(record, serverFS as ServerFsSentinels, readStandardLibrary)) as unknown as ConfineFileSystem,
  }),
};

/** 7.0 publishes its API under `./unstable/`; a compiler with no such export is read as 7.1. */
export function adapterFor(pkg: Record<string, unknown>): CompilerAdapter {
  const exported = Object.keys((pkg["exports"] ?? {}) as Record<string, unknown>);
  return exported.some((subpath) => subpath.startsWith("./unstable/")) ? UNSTABLE : STABLE;
}
