import type { Project } from "typescript/unstable/sync";
import type { ProjectFile, RootScopeFact } from "./protocol.js";
import { type ProjectSnapshot } from "./vfs.js";
export declare function computeRootScopes(roots: readonly string[] | undefined, projects: readonly Project[], snapshot: ProjectSnapshot, visited: ReadonlySet<string>, files: readonly ProjectFile[], relativeJavaScriptImports?: () => ReadonlyMap<string, readonly string[]>): RootScopeFact[] | undefined;
/** How many files more than one opened project lists. Such a file is analysed once, by the first project in sorted order. */
export declare function countFilesListedByMultipleProjects(projects: readonly Project[], snapshot: ProjectSnapshot): number;
//# sourceMappingURL=analyze-roots.d.ts.map