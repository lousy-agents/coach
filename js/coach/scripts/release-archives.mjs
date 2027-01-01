import { createHash } from "node:crypto";
import { lstatSync, mkdirSync, readFileSync } from "node:fs";
import { basename, join } from "node:path";
import { runProgram } from "./command.mjs";
import { platforms } from "./manifests.mjs";

function readChecksums(directory) {
	const digests = new Map();
	for (const line of readFileSync(join(directory, "checksums.txt"), "utf8").split("\n").filter(Boolean)) {
		const [, digest, archive] = /^([0-9a-f]{64}) [ *](\S+)$/.exec(line) ?? [];
		if (!digest) {
			throw new Error(`checksums.txt has a line that is not a SHA-256 digest and a file name: ${line}`);
		}
		if (digests.has(archive)) {
			throw new Error(`checksums.txt lists ${archive} more than once`);
		}
		digests.set(archive, digest);
	}
	return digests;
}

/** Throws unless checksums.txt lists exactly the archives that the npm packages need, and each has its listed digest. */
export function verifyArchives(directory) {
	const digests = readChecksums(directory);
	for (const { archive } of platforms) {
		if (!digests.has(archive)) {
			throw new Error(`checksums.txt does not list ${archive}`);
		}
		const actual = createHash("sha256").update(readFileSync(join(directory, archive))).digest("hex");
		if (actual !== digests.get(archive)) {
			throw new Error(`${archive} does not match checksums.txt: it lists ${digests.get(archive)}, the file has ${actual}`);
		}
		digests.delete(archive);
	}
	if (digests.size > 0) {
		throw new Error(`no npm package covers ${[...digests.keys()].join(", ")}`);
	}
}

/** Throws unless the binary is coach at this version, for this platform, by the build settings that Go records in it. */
function verifyBinary(path, { archive, goos, goarch }, version) {
	const content = readFileSync(path, "latin1");
	const found = /main\.version=([^\s"']+)/.exec(content)?.[1] ?? "of an unknown version";
	if (found !== version) {
		throw new Error(`${archive} holds coach ${found}, not ${version}`);
	}
	if (!content.includes(`build\tGOARCH=${goarch}\nbuild\tGOOS=${goos}\n`)) {
		throw new Error(`${archive} holds no binary for ${goos} ${goarch}`);
	}
}

/** Extracts the license and the binary, and nothing else, from the archive of one platform. */
export async function extractRelease(archives, platform, version, destination, signal) {
	const archive = join(archives, platform.archive);
	const files = ["LICENSE", platform.executable];
	mkdirSync(destination, { recursive: true });
	const [program, args] = archive.endsWith(".zip")
		? ["unzip", ["-q", archive, ...files, "-d", destination]]
		: ["tar", ["-xzf", archive, "-C", destination, ...files]];
	try {
		await runProgram(program, args, { signal });
	} catch (error) {
		throw new Error(`could not extract ${files.join(" and ")} from ${platform.archive}: ${error.message}`);
	}
	for (const file of files) {
		if (!lstatSync(join(destination, file)).isFile()) {
			throw new Error(`${file} in ${basename(archive)} is not a regular file`);
		}
	}
	verifyBinary(join(destination, platform.executable), platform, version);
}
