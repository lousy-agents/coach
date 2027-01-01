import type { CompilerBundle } from "./analyze-types.js";
/** Where a compiler version keeps its API, and how its modules become the parts of a bundle that differ by version. */
export interface CompilerAdapter {
    subpaths: {
        sync: string;
        ast: string;
        fs: string;
    };
    fileSystemExport: string;
    bind(api: unknown, fileSystemExport: unknown): Pick<CompilerBundle, "startSession" | "confineFileSystem">;
}
/** 7.0 publishes its API under `./unstable/`; a compiler with no such export is read as 7.1. */
export declare function adapterFor(pkg: Record<string, unknown>): CompilerAdapter;
//# sourceMappingURL=compiler-adapter.d.ts.map