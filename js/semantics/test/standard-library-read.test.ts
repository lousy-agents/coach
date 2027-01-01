import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { describe, test } from "node:test";
import { createVirtualFileSystem } from "typescript/unstable/fs";

import { compilerLibDirectories, standardLibraryReader, STANDARD_LIBRARY_MAX_BYTES, STANDARD_LIBRARY_MAX_READS } from "../dist/project-sidecar/standard-library-reader.js";
import { buildProjectSnapshot, confinedBy } from "../dist/project-sidecar/vfs.js";

// The compiler asks the host for the standard library declarations one lib.*.d.ts at a time. The snapshot answers for repository
// files and nothing else, except for a lib file the compiler's own directory holds as a regular file.
describe("the snapshot reads the standard library declarations of the resolved compiler and nothing else outside the repository", () => {
  const inDirectories = (check: (lib: string, outside: string, root: string) => void) => {
    const root = mkdtempSync(join(tmpdir(), "stdlib-read-"));
    try {
      const lib = join(root, "compiler", "lib");
      mkdirSync(join(lib, "nested"), { recursive: true });
      mkdirSync(join(root, "elsewhere"));
      for (const name of ["lib.es5.d.ts", "lib.es2015.promise.d.ts", "lib.d.ts", "other.d.ts", "lib.es5.txt", "lib..d.ts", "lib.ES5.d.ts", "nested/lib.es5.d.ts"]) {
        writeFileSync(join(lib, name), `// ${name}\n`);
      }
      writeFileSync(join(root, "elsewhere", "secret.d.ts"), "// secret\n");
      check(lib, join(root, "elsewhere"), root);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  };

  test("a lib file that is a regular file directly in the compiler's directory is read", () => {
    inDirectories((lib) => {
      const read = standardLibraryReader([lib]);
      assert.equal(read(join(lib, "lib.es5.d.ts")), "// lib.es5.d.ts\n");
      assert.equal(read(join(lib, "lib.es2015.promise.d.ts")), "// lib.es2015.promise.d.ts\n");
      assert.equal(read(join(lib, "lib.d.ts")), "// lib.d.ts\n");
    });
  });

  test("a name that is not a lib file, a name that does not exist, and a path that is not directly in the directory are misses", () => {
    inDirectories((lib, outside) => {
      const read = standardLibraryReader([lib]);
      for (const path of [
        join(lib, "other.d.ts"),
        join(lib, "lib.es5.txt"),
        join(lib, "lib..d.ts"),
        join(lib, "lib.ES5.d.ts"),
        join(lib, "lib.nonexistent.d.ts"),
        join(lib, "nested", "lib.es5.d.ts"),
        join(lib, "..", "lib.es5.d.ts"),
        join(outside, "secret.d.ts"),
        join(outside, "lib.es5.d.ts"),
      ]) {
        assert.equal(read(path), null, path);
      }
    });
  });

  test("a lib file that is a link, to a file outside or inside the directory, is a miss", () => {
    inDirectories((lib, outside) => {
      symlinkSync(join(outside, "secret.d.ts"), join(lib, "lib.dom.d.ts"));
      symlinkSync(join(lib, "lib.es5.d.ts"), join(lib, "lib.es2015.d.ts"));
      const read = standardLibraryReader([lib]);
      assert.equal(read(join(lib, "lib.dom.d.ts")), null);
      assert.equal(read(join(lib, "lib.es2015.d.ts")), null);
    });
  });

  test("a directory that is a link is not a way in, and the compiler's own directory may be one", () => {
    inDirectories((lib, outside, root) => {
      writeFileSync(join(outside, "lib.es5.d.ts"), "// outside\n");
      symlinkSync(outside, join(lib, "hop"));
      assert.equal(standardLibraryReader([lib])(join(lib, "hop", "lib.es5.d.ts")), null);

      const linked = join(root, "linked-lib");
      symlinkSync(lib, linked);
      assert.equal(standardLibraryReader([linked])(join(linked, "lib.es5.d.ts")), "// lib.es5.d.ts\n");
      assert.deepEqual(compilerLibDirectories(join(linked, "tsc")), [linked, lib]);
    });
  });

  test("a file over the size bound and a read past the count bound are misses", () => {
    inDirectories((lib) => {
      writeFileSync(join(lib, "lib.big.d.ts"), "x".repeat(33));
      const read = standardLibraryReader([lib], { maxBytes: 32, maxReads: 2 });
      assert.equal(read(join(lib, "lib.big.d.ts")), null);
      assert.equal(read(join(lib, "lib.es5.d.ts")), "// lib.es5.d.ts\n");
      assert.equal(read(join(lib, "lib.d.ts")), null);
    });
  });

  test("the bounds hold the published compiler's 108 files, the largest 2,349,483 bytes", () => {
    assert.ok(STANDARD_LIBRARY_MAX_BYTES > 2_349_483);
    assert.ok(STANDARD_LIBRARY_MAX_READS >= 108);
  });

  test("the snapshot answers a lib read from the reader and every other read outside the repository with a miss", () => {
    inDirectories((lib, outside) => {
      const snapshot = buildProjectSnapshot([], confinedBy(createVirtualFileSystem), [], standardLibraryReader([lib]));
      assert.equal(snapshot.fs.readFile?.(join(lib, "lib.es5.d.ts")), "// lib.es5.d.ts\n");
      assert.equal(snapshot.fs.readFile?.(join(outside, "secret.d.ts")), null);
      assert.equal(buildProjectSnapshot([], confinedBy(createVirtualFileSystem), []).fs.readFile?.(join(lib, "lib.es5.d.ts")), null);
    });
  });
});
