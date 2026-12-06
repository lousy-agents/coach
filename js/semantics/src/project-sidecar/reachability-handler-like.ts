import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { HANDLER_DEPTH_BOUND, arrayLiteralBehind, withoutWrappers } from "./reachability-callable-value.js";
import { couldNotBeJudged, hasHandlerType, holdsHandlerPropertyByType } from "./reachability-handler-type.js";
import { isCallToPackage } from "./reachability-package-call.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";

/** Whether a name or other value, once the syntactic forms are read, is a handler. A call that registers handlers reads it by
 * type; a use call reads a name that is a function with a body, which leaves a router held in a name out. */
export type HandlerLeaf = (expression: astns.Expression) => boolean;

/**
 * Whether an argument handed to a registration-shaped call is a handler the search left unread: a function written in place, a
 * call to anything that is not positively package code, an object literal whose handler property is one of those, an array
 * literal or spread holding one, a conditional with one in a branch, a name bound to such an array, or any other value the leaf
 * accepts, by default one whose type a framework runs (see isHandlerType). A name bound to an array literal is read through the
 * literal and then by its declared type, so `let chain: Handler[] = []` is a handler. Parentheses, `as`, `satisfies`, `<T>` and `!` are
 * looked through, so the operand is judged. A call whose arguments are none of these hands the framework nothing to run, which is
 * what an HTTP client's get and a cache's get with a key look like.
 *
 * A value typed any, or whose type the compiler could not resolve, is not counted on its own: an unresolved import is not read
 * here, so it is a known limit and not a guess. A name met again on the path being read contributes nothing, so a cycle ends,
 * and a value read past the depth bound, or one that throws, is read as unread.
 */
export function isHandlerLike(
  argument: astns.Expression,
  project: Project,
  snapshot: ProjectSnapshot,
  compiler: AstCompiler,
  leaf: HandlerLeaf = (expression) => hasHandlerType(expression, project, compiler),
): boolean {
  return readHandlers([argument], project, snapshot, compiler, leaf).unread;
}

/** What reading the arguments of a registration found: one of them is a handler the search left unread, or none is and one is
 * a value whose type reads as nothing only because the standard library is missing, so it could not be judged. */
export interface HandlerReading {
  readonly unread: boolean;
  readonly undecided: boolean;
}

export function readHandlers(
  handlers: readonly astns.Expression[],
  project: Project,
  snapshot: ProjectSnapshot,
  compiler: AstCompiler,
  leaf: HandlerLeaf = (expression) => hasHandlerType(expression, project, compiler),
): HandlerReading {
  const readings = handlers.map((handler) => new HandlerReader(project, snapshot, compiler, leaf).read(handler));
  const unread = readings.some((reading) => reading.unread);
  return { unread, undecided: !unread && readings.some((reading) => reading.undecided) };
}

class HandlerReader {
  private undecided = false;
  private readonly visiting = new Set<astns.Node>();

  constructor(
    private readonly project: Project,
    private readonly snapshot: ProjectSnapshot,
    private readonly compiler: AstCompiler,
    private readonly leaf: HandlerLeaf,
  ) {}

  /** A value that throws while it is read is read as unread. */
  read(argument: astns.Expression): HandlerReading {
    try {
      const unread = this.judge(argument, 0);
      return { unread, undecided: this.undecided };
    } catch {
      return { unread: true, undecided: false };
    }
  }

  private judge(argument: astns.Expression, depth: number): boolean {
    const { ast } = this.compiler;
    if (depth > HANDLER_DEPTH_BOUND) return true;
    const operand = withoutWrappers(argument, this.compiler);
    if (ast.isArrowFunction(operand) || ast.isFunctionExpression(operand)) return true;
    if (ast.isSpreadElement(operand)) return this.judgeNamed(operand.expression, depth);
    if (ast.isConditionalExpression(operand)) return this.judge(operand.whenTrue, depth + 1) || this.judge(operand.whenFalse, depth + 1);
    if (ast.isObjectLiteralExpression(operand)) return this.holdsHandlerProperty(operand, depth);
    if (ast.isCallExpression(operand)) return !isCallToPackage(operand, this.project, this.snapshot, this.compiler);
    return this.judgeNamed(operand, depth);
  }

  private judgeNamed(expression: astns.Expression, depth: number): boolean {
    const operand = withoutWrappers(expression, this.compiler);
    const literal = arrayLiteralBehind(operand, this.project, this.compiler);
    const handler = (literal !== undefined && this.judgeArray(literal, depth)) || this.leaf(operand);
    this.undecided = this.undecided || (!handler && couldNotBeJudged(operand, literal !== undefined, this.project, this.compiler));
    return handler;
  }

  private judgeArray(literal: astns.ArrayLiteralExpression, depth: number): boolean {
    if (this.visiting.has(literal)) return false;
    this.visiting.add(literal);
    try {
      return literal.elements.some((element) => this.judge(element, depth + 1));
    } finally {
      this.visiting.delete(literal);
    }
  }

  private holdsHandlerProperty(options: astns.ObjectLiteralExpression, depth: number): boolean {
    const { ast } = this.compiler;
    return options.properties.some((property) => {
      if (ast.isSpreadAssignment(property)) return holdsHandlerPropertyByType(property.expression, this.project, this.compiler);
      if (property.name === undefined || !ast.isIdentifier(property.name) || property.name.text !== "handler") return false;
      if (ast.isMethodDeclaration(property)) return true;
      if (ast.isPropertyAssignment(property)) return this.judge(property.initializer, depth + 1);
      return ast.isShorthandPropertyAssignment(property) && this.judge(property.name, depth + 1);
    });
  }
}
