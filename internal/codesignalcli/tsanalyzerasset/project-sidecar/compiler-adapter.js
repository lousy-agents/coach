import { stableApiSession, unstableApiSession } from "./compiler-session.js";
import { callbackFileSystem } from "./vfs-callbacks.js";
import { confinedBy } from "./vfs.js";
const UNSTABLE = {
    subpaths: { sync: "./unstable/sync", ast: "./unstable/ast", fs: "./unstable/fs" },
    fileSystemExport: "createVirtualFileSystem",
    bind: (api, createVirtualFileSystem) => ({
        startSession: unstableApiSession(api),
        confineFileSystem: confinedBy(createVirtualFileSystem),
    }),
};
const STABLE = {
    subpaths: { sync: "./sync", ast: "./ast", fs: "./fs" },
    fileSystemExport: "serverFS",
    bind: (api, serverFS) => ({
        startSession: stableApiSession(api),
        confineFileSystem: ((record, readStandardLibrary) => callbackFileSystem(record, serverFS, readStandardLibrary)),
    }),
};
/** 7.0 publishes its API under `./unstable/`; a compiler with no such export is read as 7.1. */
export function adapterFor(pkg) {
    const exported = Object.keys((pkg["exports"] ?? {}));
    return exported.some((subpath) => subpath.startsWith("./unstable/")) ? UNSTABLE : STABLE;
}
//# sourceMappingURL=compiler-adapter.js.map