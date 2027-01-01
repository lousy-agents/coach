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
export declare function mirrorInSnapshotPackages(files: readonly ProjectFile[], contentByPath: ReadonlyMap<string, string>): PackageMirrorTables;
export declare function tryParseJson(text: string): unknown;
export declare function isRecord(v: unknown): v is Record<string, unknown>;
//# sourceMappingURL=vfs-package-mirror.d.ts.map