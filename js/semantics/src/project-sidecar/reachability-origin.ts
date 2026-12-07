import type * as astns from "typescript/unstable/ast";
import type { Project, Symbol as TsSymbol } from "typescript/unstable/sync";

import { withoutWrappers } from "./reachability-callable-value.js";
import { isBareSpecifier, isDependencySpecifier } from "./reachability-dependency.js";
import { moduleBindingOf, type ModuleBinding } from "./reachability-module-binding.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";

/** How many first-party re-exports, and aliases of a binding, the search follows to where a binding comes from. A chain past
 * it is a gap, because the binding may still come from a framework. */
export const ORIGIN_HOP_CAP = 8;

/**
 * Where the value of a binding comes from, read without its framework's types:
 * - package: an import of, or a `require` of, a package the project declares, that the snapshot does not resolve, naming what
 *   it takes from it;
 * - value: an expression a first-party variable or default export holds;
 * - hop_cap: the chain of re-exports and aliases is longer than ORIGIN_HOP_CAP;
 * - untraced: anything else.
 */
export type BindingOrigin =
  | { readonly kind: "package"; readonly specifier: string; readonly exported: string }
  | { readonly kind: "value"; readonly expression: astns.Expression }
  | { readonly kind: "hop_cap" }
  | { readonly kind: "untraced" };

const UNTRACED: BindingOrigin = { kind: "untraced" };
const HOP_CAP: BindingOrigin = { kind: "hop_cap" };

/** What the walk reads and writes: the checker's project, the snapshot that says what a package.json declares, and the compiler. */
export interface OriginContext {
  readonly project: Project;
  readonly snapshot: ProjectSnapshot;
  readonly compiler: AstCompiler;
}

/**
 * Follows a name through imports, re-exports and aliases (`const server = app`) to where its value comes from. A package that
 * the snapshot resolves is never an origin: its types decide, so a workspace package or a `paths` alias named like a framework
 * is first-party code and reads as untraced. An unresolved bare specifier is a package only where a package.json declares it.
 */
export function originOfName(name: astns.Identifier, context: OriginContext): BindingOrigin {
  return followSymbol(context.project.checker.getSymbolAtLocation(name), context);
}

function followSymbol(start: TsSymbol | undefined, context: OriginContext): BindingOrigin {
  const seen = new Set<number | string>();
  let symbol = start;
  for (let hops = 0; hops <= ORIGIN_HOP_CAP; ) {
    const declaration = symbol?.declarations?.[0]?.resolve(context.project);
    if (symbol === undefined || declaration === undefined || seen.has(symbol.id)) return UNTRACED;
    seen.add(symbol.id);
    const step = stepOf(declaration, context);
    if (!("next" in step)) return step;
    symbol = step.next;
    hops += step.hops;
  }
  return HOP_CAP;
}

type Step = BindingOrigin | { readonly next: TsSymbol | undefined; readonly hops: number };

function stepOf(declaration: astns.Node, context: OriginContext): Step {
  const { ast } = context.compiler;
  const binding = moduleBindingOf(declaration, ast);
  if (binding === "local") return { next: context.project.checker.getExportSpecifierLocalTargetSymbol(declaration), hops: 1 };
  if (binding !== undefined) return crossModule(binding, context);
  if (ast.isExportAssignment(declaration)) return alias(declaration.expression, context);
  const initializer = ast.isVariableDeclaration(declaration) && (declaration.parent.flags & ast.NodeFlags.Const) !== 0 ? declaration.initializer : undefined;
  return initializer === undefined ? UNTRACED : alias(initializer, context);
}

/** The value an expression stands for: the name it is, when it is a name, and otherwise the expression itself. */
function alias(expression: astns.Expression, context: OriginContext): Step {
  const value = withoutWrappers(expression, context.compiler);
  if (!context.compiler.ast.isIdentifier(value)) return { kind: "value", expression: value };
  return { next: context.project.checker.getSymbolAtLocation(value), hops: 1 };
}

function crossModule(binding: ModuleBinding, context: OriginContext): Step {
  const { project } = context;
  const target = project.checker.getSymbolAtLocation(binding.module);
  if (target === undefined || (target.declarations?.length ?? 0) === 0) return packageOrigin(binding, context);
  const exported = project.checker.getExportsOfModule(target).find((symbol) => symbol.name === binding.exported);
  return { next: exported, hops: binding.reexport ? 1 : 0 };
}

function packageOrigin(binding: ModuleBinding, context: OriginContext): BindingOrigin {
  const specifier = binding.module.text;
  const importingFile = binding.module.getSourceFile().path;
  if (!isBareSpecifier(specifier) || !isDependencySpecifier(specifier, importingFile, context.snapshot)) return UNTRACED;
  return { kind: "package", specifier, exported: binding.exported };
}
