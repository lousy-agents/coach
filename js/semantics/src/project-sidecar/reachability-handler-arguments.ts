import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { classifyCalleeGap, enclosingImportDeclaration, leftmostIdentifier } from "./reachability-gaps.js";
import type { RegistrationShape } from "./reachability-registration.js";
import type { AstCompiler } from "./reachability-types.js";
import { VIRTUAL_ROOT, type ProjectSnapshot } from "./vfs.js";

/** One thing a registration passes that might be a function the request reaches. */
export interface HandlerCandidate {
  node: astns.Node;
  /**
   * The candidate sits where a handler is expected, so a call or something unresolvable there is reported. A value in
   * an options object that is not named like a hook is only searched when it is a function, and skipped otherwise.
   */
  expected: boolean;
}

const HOOK_PROPERTY_NAMES = new Set([
  "handler",
  "errorHandler",
  "onRequest",
  "onRequestAbort",
  "preParsing",
  "preValidation",
  "preHandler",
  "preSerialization",
  "onSend",
  "onResponse",
  "onError",
  "onTimeout",
]);

/**
 * Every argument that is not the path is a function the request may reach, middleware included, so each is a candidate; an
 * array literal of them is unpacked one level, and an options object contributes the values of its properties.
 */
export function handlerCandidates(call: astns.CallExpression, shape: RegistrationShape, ast: typeof astns): HandlerCandidate[] {
  const candidates: HandlerCandidate[] = [];
  for (let index = shape.firstHandler; index < call.arguments.length; index++) {
    const arg = call.arguments[index];
    if (ast.isArrayLiteralExpression(arg)) {
      for (const element of arg.elements) candidates.push({ node: element, expected: true });
    } else if (ast.isObjectLiteralExpression(arg)) {
      candidates.push(...optionCandidates(arg, ast));
    } else {
      candidates.push({ node: arg, expected: true });
    }
  }
  return candidates;
}

function optionCandidates(options: astns.ObjectLiteralExpression, ast: typeof astns): HandlerCandidate[] {
  const candidates: HandlerCandidate[] = [];
  for (const member of options.properties) {
    if (ast.isMethodDeclaration(member)) {
      candidates.push({ node: member, expected: true });
    } else if (ast.isPropertyAssignment(member)) {
      candidates.push(...optionValues(member.name, member.initializer, ast));
    } else if (ast.isShorthandPropertyAssignment(member)) {
      candidates.push(...optionValues(member.name, member.name as astns.Expression, ast));
    }
  }
  return candidates;
}

function optionValues(name: astns.Node, value: astns.Expression, ast: typeof astns): HandlerCandidate[] {
  const expected = (ast.isIdentifier(name) || ast.isStringLiteral(name)) && HOOK_PROPERTY_NAMES.has(name.text);
  const values = ast.isArrayLiteralExpression(value) ? [...value.elements] : [value];
  return values.map((node) => ({ node, expected }));
}

/**
 * A call whose callee is imported from a package (`express.json()`, `cors()`), or bound by `require` of one, is
 * middleware this search has no business entering. A call to a function declared in the project is not. A package
 * is an import that does not resolve into the project, or that resolves into the node_modules mirror of a package
 * the snapshot carries.
 */
export function isCallToPackage(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean {
  if (classifyCalleeGap(call, project, snapshot, compiler) === "unresolved_external") return true;
  const { ast } = compiler;
  const binding = leftmostIdentifier(call.expression, ast);
  const declaration = binding && project.checker.getSymbolAtLocation(binding)?.declarations?.[0]?.resolve(project);
  if (declaration === undefined) return false;
  return isMirroredPackageImport(declaration, project, ast) || isRequiredBinding(declaration, ast);
}

function isMirroredPackageImport(declaration: astns.Node, project: Project, ast: typeof astns): boolean {
  const importDeclaration = enclosingImportDeclaration(declaration, ast);
  if (!importDeclaration || !ast.isStringLiteral(importDeclaration.moduleSpecifier)) return false;
  const target = project.checker.getSymbolAtLocation(importDeclaration.moduleSpecifier)?.declarations?.[0]?.path;
  return target !== undefined && target.startsWith(`${VIRTUAL_ROOT}/node_modules/`);
}

function isRequiredBinding(declaration: astns.Node, ast: typeof astns): boolean {
  const initializer = ast.isVariableDeclaration(declaration) ? declaration.initializer : undefined;
  return initializer !== undefined && isBareRequire(initializer, ast);
}

function isBareRequire(expression: astns.Expression, ast: typeof astns): boolean {
  if (!ast.isCallExpression(expression) || !ast.isIdentifier(expression.expression) || expression.expression.text !== "require") return false;
  const specifier = expression.arguments[0];
  return specifier !== undefined && ast.isStringLiteral(specifier) && !specifier.text.startsWith(".") && !specifier.text.startsWith("/");
}
