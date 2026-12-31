// Runs noshow.wasm on one directory under node:wasi. Usage: node wasi.mjs <wasm> <dir>
// NOSHOW_UNPATCHED=1 keeps the write rights that node:wasi turns into a read-write open.
import { readdirSync, readFileSync } from "node:fs";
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
// uvwasi answers ENOSYS to fd_readdir on Windows. This answers it from node:fs, tracking which folder each fd is.
let memory;
if (process.env.NOSHOW_READDIR_SHIM) {
    const folders = new Map([[3, path.resolve(process.argv[3])]]);
    const listings = new Map();
    const open = calls.path_open;
    calls.path_open = (...args) => {
        const [fd, , ptr, len, , , , , opened] = args;
        const name = Buffer.from(memory.buffer, ptr >>> 0, len >>> 0).toString("utf8");
        const errno = open(...args);
        if (!errno) {
            const at = new DataView(memory.buffer).getUint32(opened >>> 0, true);
            folders.set(at, path.resolve(folders.get(fd), name));
            listings.delete(at);
        }
        return errno;
    };
    calls.fd_readdir = (fd, buf, bufLen, cookie, used) => {
        const folder = folders.get(fd);
        if (folder === undefined) return 8;
        if (cookie === 0n || !listings.has(fd)) {
            try {
                listings.set(fd, readdirSync(folder, { withFileTypes: true }));
            } catch (error) {
                return error.code === "EACCES" || error.code === "EPERM" ? 2 : 29;
            }
        }
        const entries = listings.get(fd);
        const chunks = [];
        for (let i = Number(cookie), size = 0; i < entries.length && size < bufLen; i++) {
            const name = Buffer.from(entries[i].name, "utf8");
            const head = Buffer.alloc(24);
            head.writeBigUInt64LE(BigInt(i + 1), 0);
            head.writeBigUInt64LE(BigInt(i + 1), 8);
            head.writeUInt32LE(name.length, 16);
            head.writeUInt8(entries[i].isDirectory() ? 3 : entries[i].isFile() ? 4 : entries[i].isSymbolicLink() ? 7 : 0, 20);
            chunks.push(head, name);
            size += head.length + name.length;
        }
        const bytes = Buffer.concat(chunks).subarray(0, bufLen >>> 0);
        new Uint8Array(memory.buffer).set(bytes, buf >>> 0);
        new DataView(memory.buffer).setUint32(used >>> 0, bytes.length, true);
        return 0;
    };
}
const module = await WebAssembly.compile(readFileSync(process.argv[2]));
const instance = await WebAssembly.instantiate(module, { wasi_snapshot_preview1: calls });
memory = instance.exports.memory;
process.exitCode = wasi.start(instance);
