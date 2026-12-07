import type * as astns from "typescript/unstable/ast";

import { moduleBindingOf, type ModuleBinding } from "./reachability-module-binding.js";
import type { OriginContext } from "./reachability-origin.js";
import { PRISMA_CLIENT_CLASS, PRISMA_PACKAGE, isFallbackOperator } from "./reachability-prisma-origin.js";

/**
 * Whether recognising a file's Prisma clients by where they come from leaves none of their calls unsearched. Every client the
 * file takes from @prisma/client has to be made by `new PrismaClient()` and held by a const (see isHeldClient). A client type a
 * class is handed, a client a function returns or extends, a default import, and a re-export of the package are not that: a
 * call through them is on a value the search cannot trace. Names the file takes from the package for anything else (the Prisma
 * namespace, an enum, a model type) make no client.
 */
export function prismaCallsAreSearchable(sf: astns.SourceFile, context: OriginContext): boolean {
  const { ast } = context.compiler;
  let searchable = true;
  const visit = (node: astns.Node): void => {
    if (!searchable) return;
    const binding = bindingFromPackage(node, context);
    if (ast.isExportDeclaration(node) && isFromPackage(node.moduleSpecifier, ast)) searchable = false;
    else if (binding !== undefined) searchable = bindingIsSearchable(node, binding, context);
    node.forEachChild(visit);
  };
  visit(sf);
  return searchable;
}

function isFromPackage(specifier: astns.Expression | undefined, ast: typeof astns): boolean {
  return specifier !== undefined && ast.isStringLiteral(specifier) && specifier.text === PRISMA_PACKAGE;
}

/** What a declaration binds from the package, type-only imports included, or undefined for any other declaration. A destructuring
 * `require` is read through its elements. */
function bindingFromPackage(declaration: astns.Node, context: OriginContext): ModuleBinding | undefined {
  const { ast } = context.compiler;
  if (ast.isVariableDeclaration(declaration) && !ast.isIdentifier(declaration.name)) return undefined;
  const binding = moduleBindingOf(declaration, ast, true);
  return binding !== undefined && binding !== "local" && !binding.reexport && binding.module.text === PRISMA_PACKAGE ? binding : undefined;
}

function bindingIsSearchable(declaration: astns.Node, binding: ModuleBinding, context: OriginContext): boolean {
  if (binding.exported === "default") return false;
  const wholeModule = binding.exported === "*" || binding.exported === "=";
  if (binding.exported !== PRISMA_CLIENT_CLASS && !wholeModule) return true;
  const name = bindingName(declaration, context.compiler.ast);
  if (name === undefined) return false;
  return referencesOf(name, context).every((reference) => (wholeModule ? isNamespaceUseSearchable(reference, context) : isHeldClass(reference, context)));
}

function bindingName(declaration: astns.Node, ast: typeof astns): astns.Identifier | undefined {
  const named = ast.isVariableDeclaration(declaration) || ast.isBindingElement(declaration) || ast.isImportSpecifier(declaration) || ast.isNamespaceImport(declaration) || ast.isImportEqualsDeclaration(declaration) || ast.isImportClause(declaration);
  const name = named ? declaration.name : undefined;
  return name !== undefined && ast.isIdentifier(name) ? name : undefined;
}

/** Every identifier in the declaration's file that names the same binding, other than the declaration itself. */
function referencesOf(name: astns.Identifier, context: OriginContext): astns.Identifier[] {
  const { project, compiler } = context;
  const symbol = project.checker.getSymbolAtLocation(name);
  const found: astns.Identifier[] = [];
  const visit = (node: astns.Node): void => {
    if (compiler.ast.isIdentifier(node) && node !== name && symbol !== undefined && project.checker.getSymbolAtLocation(node)?.id === symbol.id) found.push(node);
    node.forEachChild(visit);
  };
  visit(name.getSourceFile());
  return found;
}

/** Whether a reference to the class is the `new` of a client that a const holds. */
function isHeldClass(reference: astns.Identifier, context: OriginContext): boolean {
  const { ast } = context.compiler;
  const parent = reference.parent;
  if (ast.isNewExpression(parent)) return parent.expression === reference && isHeldClient(parent, context);
  return isShapeOfAssertion(parent, ast);
}

/**
 * Whether a type reference sits only in the shape a value is asserted to have, as in `globalThis as unknown as { prisma?:
 * PrismaClient }`, the way a client is kept across hot reloads. It hands no client to anything. A type a parameter, a property
 * or a variable is declared with does: the client it names comes from somewhere else.
 */
function isShapeOfAssertion(reference: astns.Node, ast: typeof astns): boolean {
  if (!ast.isTypeReferenceNode(reference)) return false;
  let node: astns.Node = reference.parent;
  while (ast.isPropertySignatureDeclaration(node) || ast.isTypeLiteralNode(node) || ast.isParenthesizedTypeNode(node)) node = node.parent;
  return ast.isAsExpression(node) || ast.isSatisfiesExpression(node);
}

/** `ns.PrismaClient` is the class, so only a held `new` of it is searchable; any other member of the namespace is not a client. */
function isNamespaceUseSearchable(reference: astns.Identifier, context: OriginContext): boolean {
  const { ast } = context.compiler;
  const parent = reference.parent;
  if (!ast.isPropertyAccessExpression(parent) || parent.expression !== reference) return false;
  if (parent.name.text !== PRISMA_CLIENT_CLASS) return true;
  return ast.isNewExpression(parent.parent) && parent.parent.expression === parent && isHeldClient(parent.parent, context);
}

/** Whether the value of a `new` is held by a const, possibly as the fallback of `held ?? new …` or `held || new …`. */
function isHeldClient(creation: astns.NewExpression, context: OriginContext): boolean {
  const { ast } = context.compiler;
  let value: astns.Node = creation;
  for (;;) {
    const parent: astns.Node = value.parent;
    if (ast.isParenthesizedExpression(parent) || ast.isAsExpression(parent) || ast.isSatisfiesExpression(parent) || ast.isNonNullExpression(parent)) value = parent;
    else if (ast.isBinaryExpression(parent) && parent.right === value && isFallbackOperator(parent.operatorToken.kind, ast)) value = parent;
    else return ast.isVariableDeclaration(parent) && parent.initializer === value && (parent.parent.flags & ast.NodeFlags.Const) !== 0;
  }
}
