import type { API, Project } from "typescript/unstable/sync";
import type { FileSystem } from "typescript/unstable/fs";
export interface CompilerSession {
    openProjects(configPaths: readonly string[]): readonly Project[];
    close(): void;
}
/** Starts a compiler that reads only through `fs`, running the native executable Coach resolved. */
export type StartSession = (fs: FileSystem, tsserverPath: string) => CompilerSession;
export declare function unstableApiSession(ApiCtor: typeof API): StartSession;
//# sourceMappingURL=compiler-session.d.ts.map