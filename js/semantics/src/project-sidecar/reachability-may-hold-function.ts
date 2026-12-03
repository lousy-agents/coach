import type { Project, Type, UnionOrIntersectionType } from "typescript/unstable/sync";

import { acceptsFunction, MAX_TYPE_DEPTH } from "./reachability-parameter-type.js";
import type { AstCompiler } from "./reachability-types.js";

/**
 * Whether a value of this type can hold a function the search never sees. Only a closed object whose every member, down to
 * MAX_TYPE_DEPTH, is plain data is read as clean: a callable, an any or unknown member, an index signature, or a type nested
 * deeper than the search reads is not. A type that contains itself is read once, so a recursive record of data is clean.
 */
export function mayHoldFunction(type: Type | undefined, project: Project, compiler: AstCompiler, path: ReadonlySet<number> = new Set()): boolean {
  if (type === undefined || path.has(type.id)) return false;
  if ((type.flags & (compiler.typeFlags.Any | compiler.typeFlags.Unknown)) !== 0 || acceptsFunction(type, project, compiler)) return true;
  const along = new Set(path).add(type.id);
  if ((type.flags & (compiler.typeFlags.Union | compiler.typeFlags.Intersection)) !== 0) {
    return (type as UnionOrIntersectionType).getTypes().some((member) => mayHoldFunction(member, project, compiler, along));
  }
  if ((type.flags & compiler.typeFlags.Object) === 0) return false;
  if (along.size > MAX_TYPE_DEPTH || project.checker.getIndexInfosOfType(type).length > 0) return true;
  return project.checker.getPropertiesOfType(type).some((property) => mayHoldFunction(project.checker.getTypeOfSymbol(property), project, compiler, along));
}
