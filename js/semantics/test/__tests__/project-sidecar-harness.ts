/**
 * Shared spawn harness for project-sidecar acceptance tests. Kept out of
 * project-sidecar.test.ts so the suite file stays below cognitive-complexity
 * thresholds while this helper owns the process I/O state machine.
 */
import { type ChildProcess, spawn } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const PACKAGE_ROOT = fileURLToPath(new URL("../..", import.meta.url));
export const BIN_PATH = join(PACKAGE_ROOT, "bin", "coach-ts-project-sidecar");

// The TypeScript the suite runs on. Unset, it is the one installed in this package; CI sets it to run the suite on every
// supported version, and a version that is not installed fails the run rather than falling back to another.
function compilerModules(requested = process.env.COACH_TEST_TYPESCRIPT): string {
  const own = join(PACKAGE_ROOT, "node_modules");
  if (!requested) return own;
  const apart = join(PACKAGE_ROOT, "compilers", `ts-${requested.split(".").slice(0, 2).join(".")}`, "node_modules");
  const modules = existsSync(apart) ? apart : own;
  const installed = JSON.parse(readFileSync(join(modules, "typescript", "package.json"), "utf8")).version;
  if (installed !== requested) throw new Error(`COACH_TEST_TYPESCRIPT is ${requested}, but ${modules} holds ${installed}`);
  return modules;
}

export const DEFAULT_COMPILER_MODULE = join(compilerModules(), "typescript");
export const DEFAULT_NATIVE_PACKAGE = join(compilerModules(), "@typescript", `typescript-${process.platform}-${process.arch}`);

/** What the compiler under test puts before "sync" and "fs" in its export names: 7.1 dropped 7.0's "unstable/". */
export const API_EXPORT_PREFIX = "./unstable/sync" in JSON.parse(readFileSync(join(DEFAULT_COMPILER_MODULE, "package.json"), "utf8")).exports ? "./unstable/" : "./";

export interface WireFile {
  path: string;
  content_b64: string;
}

export interface WireRequest {
  version: number;
  op: string;
  id: number;
  files: WireFile[];
  listing_paths?: string[];
  roots?: string[];
  timeout_ms?: number;
}

export interface WireEdge {
  from: string;
  to: string;
  kind: string;
  site?: string;
  resolution?: string;
}

export interface WireDiagnostic {
  code: string;
  message: string;
  path?: string;
}

export interface WireCallGraphEdge {
  from: string;
  to: string;
}

export interface WireReachabilityStep {
  node_id: string;
}

export interface WireReachabilityFact {
  id: string;
  kind: string;
  confidence: string;
  source: string;
  sink: string;
  path: WireReachabilityStep[];
  algorithm_version: string;
  backend?: string;
}

export interface WireResponse {
  version: number;
  id: number;
  import_edges?: WireEdge[];
  call_graph?: WireCallGraphEdge[];
  reachability_facts?: WireReachabilityFact[];
  coverage: {
    phase: string;
    complete: boolean;
    counts?: Record<string, number>;
    budgets?: Record<string, number>;
    diagnostics?: WireDiagnostic[];
  };
  error?: { kind: string; message: string };
}

export function file(path: string, content: string): WireFile {
  return { path, content_b64: Buffer.from(content, "utf8").toString("base64") };
}

let nextId = 1;

type PartialRequest = Omit<WireRequest, "version" | "op" | "id"> & Partial<Pick<WireRequest, "version" | "op" | "id">>;

export interface SidecarRun {
  exitCode: number | null;
  stdout: string;
  stderr: string;
}

export function runSidecar(
  request: PartialRequest,
  env?: Record<string, string>,
  args?: readonly string[],
): Promise<{ response: WireResponse; rawLine: string; exitCode: number | null }> {
  const argv =
    args === undefined
      ? [`--compiler-module=${DEFAULT_COMPILER_MODULE}`, `--native-package=${DEFAULT_NATIVE_PACKAGE}`]
      : [...args];
  return spawnAndCollect(BIN_PATH, fullRequest(request), env, argv).then(readResponse);
}

/** Like `runSidecar`, with a budget the caller picks, so a hung sidecar fails the row inside the row's own timeout. */
export function runSidecarWithin(
  budgetMs: number,
  request: PartialRequest,
): Promise<{ response: WireResponse; rawLine: string; exitCode: number | null }> {
  const argv = [`--compiler-module=${DEFAULT_COMPILER_MODULE}`, `--native-package=${DEFAULT_NATIVE_PACKAGE}`];
  return spawnAndCollect(BIN_PATH, fullRequest(request), undefined, argv, budgetMs).then(readResponse);
}

export function spawnSidecarWithoutResponse(request: PartialRequest, args: readonly string[]): Promise<SidecarRun> {
  return spawnAndCollect(BIN_PATH, fullRequest(request), undefined, args);
}

function fullRequest(request: PartialRequest): WireRequest {
  return { version: 1, op: "analyze_project", id: nextId++, ...request };
}

export const SIDECAR_BUDGET_MS = 30000;

export function spawnAndCollect(
  binPath: string,
  request: WireRequest,
  env?: Record<string, string>,
  args?: readonly string[],
  budgetMs = SIDECAR_BUDGET_MS,
): Promise<SidecarRun> {
  return new Promise((resolve, reject) => {
    const child = spawn(binPath, args ? [...args] : [], {
      detached: true,
      stdio: ["pipe", "pipe", "pipe"],
      env: { ...process.env, ...env },
    });
    const buckets = { stdout: "", stderr: "" };
    let settled = false;

    const finish = (fn: () => void) => {
      if (settled) return;
      settled = true;
      clearTimeout(budget);
      killProcessGroup(child);
      fn();
    };

    const budget = setTimeout(() => {
      finish(() => {
        reject(new Error(`sidecar did not exit within the test budget; stderr so far: ${buckets.stderr}`));
      });
    }, budgetMs);
    budget.unref();

    child.stdout.setEncoding("utf8");
    child.stdout.on("data", (chunk: string) => {
      buckets.stdout += chunk;
    });
    child.stderr.setEncoding("utf8");
    child.stderr.on("data", (chunk: string) => {
      buckets.stderr += chunk;
    });
    child.on("error", (err) => finish(() => reject(err)));
    child.on("exit", (code) => finish(() => resolve({ exitCode: code, stdout: buckets.stdout, stderr: buckets.stderr })));

    child.stdin.write(`${JSON.stringify(request)}\n`);
    child.stdin.end();
  });
}

/** The sidecar starts a native compiler that inherits its pipes: killing only the sidecar leaves that child holding them, and `node --test` waits for it. */
function killProcessGroup(child: ChildProcess): void {
  if (child.pid === undefined) return;
  try {
    process.kill(-child.pid, "SIGKILL");
  } catch {
    // The group is already gone.
  }
}

function readResponse(run: SidecarRun): { response: WireResponse; rawLine: string; exitCode: number | null } {
  const newline = run.stdout.indexOf("\n");
  const rawLine = newline === -1 ? run.stdout : run.stdout.slice(0, newline);
  if (rawLine.trim() === "") {
    throw new Error(`sidecar exited (code ${run.exitCode}) without a response line; stderr: ${run.stderr}`);
  }
  try {
    return { response: JSON.parse(rawLine) as WireResponse, rawLine, exitCode: run.exitCode };
  } catch (err) {
    throw new Error(`malformed response JSON: ${String(err)}; line=${rawLine}`);
  }
}

export function edgesTo(response: WireResponse, to: string): WireEdge[] {
  return (response.import_edges ?? []).filter((e) => e.to === to);
}
