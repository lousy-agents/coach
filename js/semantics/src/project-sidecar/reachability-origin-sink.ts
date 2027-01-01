import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { ORIGIN_HOP_CAP } from "./reachability-origin.js";
import { sinkByOrigin } from "./reachability-prisma-origin.js";
import { GAP_UNRESOLVED_TYPE } from "./reachability-registry.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";

/**
 * Records a call as a data-layer call, or names why it could not be told, when it is a registry method on a Prisma client
 * recognised by where it comes from (see sinkByOrigin). It says whether the call was one or the other; any other call is left to
 * the walk's other readings.
 */
export function recordSinkByOrigin(
  call: astns.CallExpression,
  sourceId: string,
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
): boolean {
  const found = sinkByOrigin(call, { project, snapshot, compiler });
  if (found === undefined) return false;
  if (found.kind === "sink") {
    acc.recordFact(sourceId, found.sinkId, true);
    return true;
  }
  acc.recordUncleanSource(sourceId);
  acc.recordGap(
    GAP_UNRESOLVED_TYPE,
    `call target comes through more than ${ORIGIN_HOP_CAP} first-party re-exports, so the search does not follow it to where the client is made and further reachability from here is unverified`,
    call,
    sf,
    snapshot,
  );
  return true;
}
