import { closeSync, constants, fstatSync, openSync, readFileSync, realpathSync } from "node:fs";
import { dirname, join } from "node:path";

/**
 * The compiler asks the host for each standard library declaration file (lib.es5.d.ts and the rest) it needs. The snapshot has
 * none of them, and answers every other read outside the repository with a miss; this is the one read it adds.
 *
 * The bounds come from the published compiler, version 7.0.2: 108 files, the largest 2,349,483 bytes (lib.dom.d.ts). A file is
 * read at most once per request in practice, so the count leaves room for a project per tsconfig without leaving a scan able
 * to read without end.
 */
export const STANDARD_LIBRARY_MAX_BYTES = 4 * 1024 * 1024;
export const STANDARD_LIBRARY_MAX_READS = 512;

export interface StandardLibraryBounds {
  readonly maxBytes: number;
  readonly maxReads: number;
}

const STANDARD_LIBRARY_FILE = /^lib(\.[a-z0-9]+)*\.d\.ts$/;

/**
 * The directories the compiler keeps its standard library in: the directory of the executable Coach resolved, and the same
 * directory with its links resolved, because the compiler names the files from the path it was started as.
 */
export function compilerLibDirectories(tsserverPath: string): readonly string[] {
  const directory = dirname(tsserverPath).replaceAll("\\", "/");
  try {
    const resolved = realpathSync(dirname(tsserverPath)).replaceAll("\\", "/");
    return resolved === directory ? [directory] : [directory, resolved];
  } catch {
    return [directory];
  }
}

/**
 * A reader of standard library declaration files. A file is read only when it is named lib.<name>.d.ts, sits directly in one of
 * the directories, is a regular file that is not a link, and has the same real path as the real directory's entry of that name,
 * so no link, in the file or on the way to it, leads out. Anything else, a file over the size bound, a read past the count
 * bound, or any failure, is a miss, and the compiler then runs without the declarations.
 */
export function standardLibraryReader(
  libDirectories: readonly string[],
  bounds: StandardLibraryBounds = { maxBytes: STANDARD_LIBRARY_MAX_BYTES, maxReads: STANDARD_LIBRARY_MAX_READS },
): (fileName: string) => string | null {
  let reads = 0;
  return (fileName) => {
    const path = fileName.replaceAll("\\", "/");
    const slash = path.lastIndexOf("/");
    const directory = path.slice(0, slash);
    const name = path.slice(slash + 1);
    if (slash <= 0 || !libDirectories.includes(directory) || !STANDARD_LIBRARY_FILE.test(name) || reads >= bounds.maxReads) return null;
    reads += 1;
    try {
      return readRegularFile(path, join(realpathSync(directory), name), bounds.maxBytes);
    } catch {
      return null;
    }
  };
}

function readRegularFile(path: string, expectedRealPath: string, maxBytes: number): string | null {
  if (realpathSync(path) !== expectedRealPath) return null;
  const descriptor = openSync(path, constants.O_RDONLY | constants.O_NOFOLLOW);
  try {
    const info = fstatSync(descriptor);
    return info.isFile() && info.size <= maxBytes ? readFileSync(descriptor, "utf8") : null;
  } finally {
    closeSync(descriptor);
  }
}
