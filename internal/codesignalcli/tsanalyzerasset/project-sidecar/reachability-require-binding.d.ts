import type * as astns from "typescript/unstable/ast";
import type { ModuleBinding } from "./reachability-module-binding.js";
/** What a variable takes from a module by `const x = require("m")`: the whole module, named "=". */
export declare function requiredWhole(declaration: astns.Node, ast: typeof astns): ModuleBinding | undefined;
/** What a name destructured from `require("m")` takes from the module: the property it names. */
export declare function destructuredRequire(element: astns.BindingElement, ast: typeof astns): ModuleBinding | undefined;
//# sourceMappingURL=reachability-require-binding.d.ts.map