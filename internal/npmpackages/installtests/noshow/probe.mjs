// Runs inside the project that installed @lousy-agents/noshow-scan, and scans a repository with the program it names.
import { spawnSync } from "node:child_process";
import { binaryPath } from "@lousy-agents/noshow-scan";

const [root] = process.argv.slice(2);
try {
	const program = binaryPath();
	const deadline = new Date(Date.now() + 60_000).toISOString();
	const input = JSON.stringify({ schema_version: "1", root, ignored: [], deadline });
	const { status, stdout, stderr, error } = spawnSync(program, [], { input, encoding: "utf8", env: {}, maxBuffer: 256 * 1024 * 1024 });
	console.log(JSON.stringify({ program, status, stdout, stderr: error?.message ?? stderr }));
} catch (error) {
	console.log(JSON.stringify({ code: error.code, message: error.message }));
}
