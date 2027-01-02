import fs, { writeFileSync } from "node:fs";
import promises from "node:fs/promises";
import { syncBuiltinESMExports } from "node:module";
import { dirname, join, resolve } from "node:path";

// rivalAfterChecks acts as a second process that is quick: it makes the file as soon as someone has only looked whether it is there.
export function rivalAfterChecks(path: string): void {
  const come = (asked: unknown) => {
    if (typeof asked !== "string" || resolve(asked) !== path) return;
    writeFileSync(path, "rival");
    writeFileSync(join(dirname(path), "rival-was-first"), "");
  };
  const calls = fs as unknown as Record<string, (...args: unknown[]) => unknown>;
  for (const name of ["existsSync", "accessSync", "statSync", "lstatSync"]) {
    const real = calls[name] as (...args: unknown[]) => unknown;
    calls[name] = (...args) => {
      try {
        return real(...args);
      } finally {
        come(args[0]);
      }
    };
  }
  const waiting = promises as unknown as Record<string, (...args: unknown[]) => Promise<unknown>>;
  for (const name of ["access", "stat", "lstat", "readFile"]) {
    const real = waiting[name] as (...args: unknown[]) => Promise<unknown>;
    waiting[name] = (...args) => real(...args).finally(() => come(args[0]));
  }
  syncBuiltinESMExports();
}
