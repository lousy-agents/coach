import type * as astns from "typescript/unstable/ast";
export declare function isDynamicImport(node: astns.Node, ast: typeof astns): node is astns.CallExpression;
/** The first dynamic import() call in node, itself included. */
export declare function firstDynamicImport(node: astns.Node, ast: typeof astns): astns.CallExpression | undefined;
export declare function containsDynamicImport(node: astns.Node, ast: typeof astns): boolean;
//# sourceMappingURL=reachability-dynamic.d.ts.map