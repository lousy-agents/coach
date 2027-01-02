// Builds noshow-scan for every platform from this checkout, and packs it for npm. Needs Go and npm.
import { chmodSync, copyFileSync, mkdirSync, mkdtempSync, readdirSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { basename, dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { runProgram, runScript } from "../../coach/scripts/command.mjs";
import { readOptions } from "../../coach/scripts/options.mjs";
import { npmPack, versionFrom } from "../../coach/scripts/release-packages.mjs";
import { mainManifest, platformManifest, platforms } from "./manifests.mjs";

const source = join(dirname(fileURLToPath(import.meta.url)), "..");
const root = join(source, "..", "..");

const options = readOptions(["tag", "out"], "node pack.mjs --tag <vX.Y.Z> --out <folder>");

async function build(platform, output, signal) {
	const env = { ...process.env, CGO_ENABLED: "0", GOOS: platform.goos, GOARCH: platform.goarch, GOFLAGS: "" };
	await runProgram("go", ["build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w", "-o", output, "./cmd/noshow-scan"], { cwd: root, env, signal });
}

/** Lays out one package and packs it. The modes are set by hand, because the user's umask would change them. */
async function pack(stage, manifest, page, files, signal) {
	const directory = mkdtempSync(join(stage, "package-"));
	const contents = [
		[join(root, "LICENSE"), "LICENSE", 0o644],
		[join(source, "npm-pages", page), "README.md", 0o644],
		...files,
	];
	for (const [from, to, mode] of contents) {
		mkdirSync(dirname(join(directory, to)), { recursive: true });
		copyFileSync(from, join(directory, to));
		chmodSync(join(directory, to), mode);
	}
	writeFileSync(join(directory, "package.json"), `${JSON.stringify(manifest, null, 2)}\n`);
	chmodSync(join(directory, "package.json"), 0o644);
	return join(stage, await npmPack(directory, manifest, stage, signal));
}

async function packInto(stage, version, signal) {
	const packed = [];
	for (const platform of platforms) {
		const program = platform.os === "win32" ? "noshow-scan.exe" : "noshow-scan";
		const built = join(stage, `${platform.os}-${platform.cpu}-${program}`);
		await build(platform, built, signal);
		const files = [[built, `bin/${program}`, 0o755]];
		packed.push(await pack(stage, platformManifest(platform, version), "platform.md", files, signal));
	}
	const library = ["index.js", "index.d.ts"].map((name) => [join(source, name), name, 0o644]);
	packed.push(await pack(stage, mainManifest(version), "main.md", library, signal));
	return packed;
}

await runScript("pack", async (signal) => {
	const version = versionFrom(options.tag);
	const out = resolve(options.out);
	mkdirSync(out, { recursive: true });
	const existing = readdirSync(out);
	if (existing.length > 0) {
		throw new Error(`${options.out} is not empty: it holds ${existing.join(", ")}`);
	}
	// The tarballs move out once all of them are packed, so a failure before that leaves the folder empty.
	const stage = mkdtempSync(join(out, ".packing-"));
	try {
		for (const tarball of await packInto(stage, version, signal)) {
			renameSync(tarball, join(out, basename(tarball)));
		}
	} finally {
		rmSync(stage, { recursive: true, force: true, maxRetries: 5 });
	}
});
