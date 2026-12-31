// Runs noshow.wasm on one directory under node:wasi. Usage: node wasi.mjs <wasm> <dir>
// NOSHOW_UNPATCHED=1 keeps the write rights that node:wasi turns into a read-write open.
import { readFileSync } from "node:fs";
import path from "node:path";
import { WASI } from "node:wasi";

const writeRights = [0n, 6n, 8n, 22n].reduce((mask, bit) => mask | (1n << bit), 0n);
const env = {};
for (const name of ["NOSHOW_HOST_WINDOWS", "NOSHOW_DIRFS", "SPIKE_TIMEOUT"]) {
    if (process.env[name]) {
        env[name] = process.env[name];
    }
}
const wasi = new WASI({
    version: "preview1",
    args: ["noshowspike", "/repo"],
    env,
    preopens: { "/repo": path.resolve(process.argv[3]) },
});
const calls = { ...wasi.wasiImport };
if (!process.env.NOSHOW_UNPATCHED) {
    const open = calls.path_open;
    calls.path_open = (fd, dirflags, ptr, len, oflags, base, inheriting, fdflags, opened) =>
        open(fd, dirflags, ptr, len, oflags, base & ~writeRights, inheriting & ~writeRights, fdflags, opened);
}
if (process.env.NOSHOW_TRACE) {
    const seen = new Set();
    for (const [name, call] of Object.entries(calls)) {
        calls[name] = (...args) => {
            const errno = call(...args);
            if (errno && !seen.has(`${name} ${errno}`)) {
                seen.add(`${name} ${errno}`);
                console.error(`trace ${name} errno=${errno} args=${args.join(",")}`);
            }
            return errno;
        };
    }
}
const module = await WebAssembly.compile(readFileSync(process.argv[2]));
const instance = await WebAssembly.instantiate(module, { wasi_snapshot_preview1: calls });
process.exitCode = wasi.start(instance);
