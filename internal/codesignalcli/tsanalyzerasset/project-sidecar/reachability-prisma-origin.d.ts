import type * as astns from "typescript/unstable/ast";
import { type OriginContext } from "./reachability-origin.js";
export declare const PRISMA_PACKAGE = "@prisma/client";
export declare const PRISMA_CLIENT_CLASS = "PrismaClient";
/** What a call's receiver is, read from where its binding comes from: the sink node ID of a data-layer call on a Prisma client
 * made by `new PrismaClient()` of an import of @prisma/client, hop_cap when the chain of re-exports is too long to follow, and
 * undefined for any other call. */
export type SinkByOrigin = {
    readonly kind: "sink";
    readonly sinkId: string;
} | {
    readonly kind: "hop_cap";
};
/**
 * The data-layer call a call is when @prisma/client's types are not in the snapshot: a registry method of the client, or of one
 * of its models (`prisma.$queryRaw(...)`, `prisma.user.findMany()`), on a name that a const holds `new PrismaClient()` for. The
 * client is read from where it comes from, so a name the project gives it, or the modules it passes through, change nothing.
 */
export declare function sinkByOrigin(call: astns.CallExpression, context: OriginContext): SinkByOrigin | undefined;
export type ClientVerdict = "client" | "not_client" | "hop_cap";
/** Whether a name holds a Prisma client, by the origin of the value it holds. */
export declare function isPrismaClient(name: astns.Identifier, context: OriginContext): ClientVerdict;
export declare function isFallbackOperator(operator: astns.SyntaxKind, ast: typeof astns): boolean;
//# sourceMappingURL=reachability-prisma-origin.d.ts.map