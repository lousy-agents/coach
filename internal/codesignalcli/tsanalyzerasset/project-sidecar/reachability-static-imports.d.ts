import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import { type SpecifierNode } from "./edges-resolve.js";
import { type ProjectSnapshot } from "./vfs.js";
interface StaticImport {
    file?: astns.SourceFile;
    unestablished?: SpecifierNode;
}
export declare function staticImportOf(node: astns.Node, sf: astns.SourceFile, project: Project, snapshot: ProjectSnapshot, ast: typeof astns): StaticImport;
export {};
//# sourceMappingURL=reachability-static-imports.d.ts.map