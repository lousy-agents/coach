import fs from "node:fs";
import promises from "node:fs/promises";
import { syncBuiltinESMExports } from "node:module";
import { resolve } from "node:path";

type Call = (...args: unknown[]) => unknown;

// onceLooked acts as a second process that is quick: it acts as soon as someone has only looked whether the path is there.
export function onceLooked(path: string, act: () => void): void {
  let acted = false;
  const looked = (asked: unknown) => {
    if (acted || resolve(String(asked)) !== path) return;
    acted = true;
    act();
  };
  const now = fs as unknown as Record<string, Call>;
  for (const name of ["existsSync", "accessSync", "statSync", "lstatSync"]) {
    const real = now[name] as Call;
    now[name] = (...args) => {
      try {
        return real(...args);
      } finally {
        looked(args[0]);
      }
    };
  }
  const later = promises as unknown as Record<string, Call>;
  for (const name of ["access", "stat", "lstat"]) {
    const real = later[name] as (...args: unknown[]) => Promise<unknown>;
    later[name] = (...args) => real(...args).finally(() => looked(args[0]));
  }
  syncBuiltinESMExports();
}
