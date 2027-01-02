import type { Project } from "typescript/unstable/sync";
import type { ProjectFile } from "./protocol.js";
import { type ProjectSnapshot } from "./vfs.js";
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
export declare function migrateBaseUrl(projects: readonly Project[], files: readonly ProjectFile[], snapshot: ProjectSnapshot): BaseUrlMigration;
//# sourceMappingURL=base-url.d.ts.map