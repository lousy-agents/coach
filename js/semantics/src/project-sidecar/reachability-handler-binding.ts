import type * as astns from "typescript/unstable/ast";
import type { Project, Symbol as TsSymbol } from "typescript/unstable/sync";

import type { AstCompiler } from "./reachability-types.js";

/** A handler the search can enter as a function: the function itself, and the name it is identified by where it has one. */
export interface ResolvedHandler {
  fn: astns.FunctionDeclaration | astns.ArrowFunction | astns.FunctionExpression;
  name?: string;
}

/**
 * The handler a variable holds: a const, or a let that nothing writes after its declaration, whose initializer is an arrow or
 * a function expression. A var, a let written anywhere in its file, or any other initializer is not one, so a handler that
 * could hold a different function at the call is never searched as if it were this one.
 */
export function boundHandler(declaration: astns.Node, symbol: TsSymbol, project: Project, compiler: AstCompiler): ResolvedHandler | undefined {
  const { ast } = compiler;
  if (!ast.isVariableDeclaration(declaration) || !ast.isIdentifier(declaration.name)) return undefined;
  const initializer = declaration.initializer;
  if (initializer === undefined || !(ast.isArrowFunction(initializer) || ast.isFunctionExpression(initializer))) return undefined;
  const listFlags = declaration.parent.flags;
  const isConst = (listFlags & ast.NodeFlags.Const) !== 0;
  const isUnwrittenLet = (listFlags & ast.NodeFlags.Let) !== 0 && !isWritten(symbol, declaration.getSourceFile(), project, compiler);
  return isConst || isUnwrittenLet ? { fn: initializer, name: declaration.name.text } : undefined;
}

/** Whether any identifier in sourceFile naming symbol is the target of a write. A let cannot be written from another module. */
function isWritten(symbol: TsSymbol, sourceFile: astns.SourceFile, project: Project, compiler: AstCompiler): boolean {
  let written = false;
  const visit = (node: astns.Node): void => {
    if (written) return;
    if (compiler.ast.isIdentifier(node) && isWriteTarget(node, compiler.ast) && writtenSymbol(node, project, compiler)?.id === symbol.id) {
      written = true;
      return;
    }
    node.forEachChild(visit);
  };
  sourceFile.forEachChild(visit);
  return written;
}

/** The variable a write target names. In a shorthand destructuring target ({ h } = ...) the name is the property's at the
 * checker, so the variable is the shorthand's value symbol. */
function writtenSymbol(identifier: astns.Identifier, project: Project, compiler: AstCompiler): TsSymbol | undefined {
  const parent = identifier.parent;
  if (compiler.ast.isShorthandPropertyAssignment(parent)) return project.checker.getShorthandAssignmentValueSymbol(parent);
  return project.checker.getSymbolAtLocation(identifier);
}

/** An assignment or compound assignment's left side, the operand of ++ or --, or a destructuring target of an assignment or a for-of/in loop. */
function isWriteTarget(identifier: astns.Identifier, ast: typeof astns): boolean {
  const target = destructuringRoot(identifier, ast);
  const parent = target.parent;
  if (ast.isPrefixUnaryExpression(parent) || ast.isPostfixUnaryExpression(parent)) {
    return parent.operator === ast.SyntaxKind.PlusPlusToken || parent.operator === ast.SyntaxKind.MinusMinusToken;
  }
  return isLoopVariable(target, ast) || isAssignedTo(target, ast);
}

/** Whether parent is parentheses, as, satisfies, a type assertion or a non-null assertion around node, which leave node the
 * thing written: `(h) = f`, `(h as T) = f` and `h! = f` all write h. */
function isWrapperOf(parent: astns.Node, node: astns.Node, ast: typeof astns): boolean {
  const wraps =
    ast.isParenthesizedExpression(parent) ||
    ast.isAsExpression(parent) ||
    ast.isSatisfiesExpression(parent) ||
    ast.isTypeAssertion(parent) ||
    ast.isNonNullExpression(parent);
  return wraps && (parent as astns.ParenthesizedExpression).expression === node;
}

/** Whether target is the variable a for-of or for-in loop assigns on each pass, written plainly or as a destructuring pattern. */
function isLoopVariable(target: astns.Node, ast: typeof astns): boolean {
  const parent = target.parent;
  return (ast.isForOfStatement(parent) || ast.isForInStatement(parent)) && parent.initializer === target;
}

/** The outermost wrapper or array or object literal target sits in as an element, or target itself. */
function destructuringRoot(target: astns.Node, ast: typeof astns): astns.Node {
  let node: astns.Node = target;
  for (;;) {
    const parent = node.parent;
    const holds =
      ast.isArrayLiteralExpression(parent) ||
      ast.isObjectLiteralExpression(parent) ||
      ast.isShorthandPropertyAssignment(parent) ||
      ast.isSpreadElement(parent) ||
      ast.isSpreadAssignment(parent) ||
      (ast.isPropertyAssignment(parent) && parent.initializer === node) ||
      isWrapperOf(parent, node, ast);
    if (!holds) return node;
    node = parent;
  }
}

function isAssignedTo(target: astns.Node, ast: typeof astns): boolean {
  const parent = target.parent;
  if (!ast.isBinaryExpression(parent) || parent.left !== target) return false;
  const operator = parent.operatorToken.kind;
  return operator >= ast.SyntaxKind.FirstAssignment && operator <= ast.SyntaxKind.LastAssignment;
}
