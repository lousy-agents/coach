/** Thrown for a compiler module that failed to resolve/load/declare the
 * required unstable API surface, or for a missing/invalid --native-package
 * argument. Distinct from SidecarBackendError, which covers a loaded
 * compiler whose native backend then fails to spawn. */
export declare class CompilerLoadError extends Error {
}
//# sourceMappingURL=compiler-load-error.d.ts.map