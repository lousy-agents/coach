import type { API, Project } from "typescript/unstable/sync";
import type { FileSystem } from "typescript/unstable/fs";
export interface CompilerSession {
    openProjects(configPaths: readonly string[]): readonly Project[];
    close(): void;
}
/** Starts a compiler that reads only through `fs`, running the native executable Coach resolved. */
export type StartSession = (fs: FileSystem, tsserverPath: string) => CompilerSession;
export declare function unstableApiSession(ApiCtor: typeof API): StartSession;
interface StableApi {
    createSnapshot(params: {
        openProjects: string[];
    }): {
        getProjects(): readonly StableProject[];
    };
    close(): void;
}
interface StableProject {
    parsedCommandLine: {
        fileNames: readonly string[];
        options: unknown;
    };
}
/** 7.1 keeps a project's root files and options under its parsed command line; the sidecar reads them off the project. */
export declare function stableApiSession(ApiCtor: new (options: {
    fs: unknown;
    tsserverPath: string;
}) => StableApi): StartSession;
export {};
//# sourceMappingURL=compiler-session.d.ts.map