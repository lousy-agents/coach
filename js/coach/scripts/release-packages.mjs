import { chmodSync, copyFileSync, existsSync, mkdirSync, mkdtempSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { runProgram } from "./command.mjs";
import { mainManifest, platformManifest, platforms } from "./manifests.mjs";
import { extractRelease, verifyArchives } from "./release-archives.mjs";
import { tarballName } from "./tarball-names.mjs";

const source = join(dirname(fileURLToPath(import.meta.url)), "..");
const launcher = join(source, "bin", "coach.js");
const pages = { main: join(source, "npm-pages", "main.md"), platform: join(source, "npm-pages", "platform.md") };

/** Reads the version from a release tag, such as 1.2.3 from v1.2.3. */
export function versionFrom(tag) {
	const number = "(?:0|[1-9]\\d*)";
	const identifier = `(?:${number}|\\d*[A-Za-z-][0-9A-Za-z-]*)`;
	const match = new RegExp(`^v(${number}\\.${number}\\.${number}(?:-${identifier}(?:\\.${identifier})*)?)$`).exec(tag);
	if (!match) {
		throw new Error(`${tag} is not a release tag: it must be v and a full version, such as v1.2.3`);
	}
	return match[1];
}

/** Lays out one package. The modes are set by hand because npm packs them, and the user's umask would change them. */
function stagePackage(directory, { manifest, license, page, program, programName }) {
	const bin = join(directory, "bin");
	mkdirSync(bin, { recursive: true });
	copyFileSync(license, join(directory, "LICENSE"));
	copyFileSync(page, join(directory, "README.md"));
	copyFileSync(program, join(bin, programName));
	writeFileSync(join(directory, "package.json"), `${JSON.stringify(manifest, null, 2)}\n`);
	chmodSync(join(directory, "LICENSE"), 0o644);
	chmodSync(join(directory, "README.md"), 0o644);
	chmodSync(join(directory, "package.json"), 0o644);
	chmodSync(join(bin, programName), 0o755);
}

export async function npmPack(directory, { name, version }, destination, signal) {
	const options = ["--loglevel=error", "--dry-run=false", "--ignore-scripts", "--pack-destination", destination];
	await runProgram("npm", ["pack", ...options], { cwd: directory, signal });
	const tarball = tarballName(name, version);
	if (!existsSync(join(destination, tarball))) {
		throw new Error(`npm wrote no ${tarball}`);
	}
	return tarball;
}

async function packInto(stage, { archives, version, signal }) {
	const tarballs = join(stage, "tarballs");
	mkdirSync(tarballs);
	const packed = [];
	const pack = async (name, contents) => {
		const directory = join(stage, name);
		stagePackage(directory, contents);
		packed.push(await npmPack(directory, contents.manifest, tarballs, signal));
	};

	for (const platform of platforms) {
		const target = `${platform.os}-${platform.cpu}`;
		const extracted = join(stage, `${target}-archive`);
		await extractRelease(archives, platform, version, extracted, signal);
		await pack(target, {
			manifest: platformManifest(platform, version),
			license: join(extracted, "LICENSE"),
			page: pages.platform,
			program: join(extracted, platform.executable),
			programName: platform.executable,
		});
	}
	await pack("main", {
		manifest: mainManifest(version),
		license: join(stage, "linux-x64", "LICENSE"),
		page: pages.main,
		program: launcher,
		programName: "coach.js",
	});
	return packed.map((tarball) => join(tarballs, tarball));
}

/**
 * Packs a release into a folder that exists and is empty. The tarballs move there once all of them are packed, so a
 * failure before that leaves the folder empty.
 */
export async function packRelease({ archives, tag, out, signal }) {
	const version = versionFrom(tag);
	verifyArchives(archives);
	const stage = mkdtempSync(join(out, ".packing-"));
	try {
		const tarballs = await packInto(stage, { archives, version, signal });
		for (const tarball of tarballs) {
			renameSync(tarball, join(out, tarball.slice(dirname(tarball).length + 1)));
		}
	} finally {
		rmSync(stage, { recursive: true, force: true, maxRetries: 5 });
	}
}
