import { execFile } from "node:child_process";
import { constants } from "node:os";
import { promisify } from "node:util";

/** Runs a program, and rejects with what it wrote to standard error if it fails. */
export const runProgram = promisify(execFile);

/**
 * Runs the work of a script. SIGINT, SIGTERM or SIGHUP aborts the signal that the work gets, so that it can clean up,
 * and the script then exits with 128 plus the signal's number. Any failure exits 1 with one message.
 */
export async function runScript(name, work) {
	const interruption = new AbortController();
	for (const signal of ["SIGINT", "SIGTERM", "SIGHUP"]) {
		process.on(signal, () => interruption.abort(signal));
	}
	try {
		await work(interruption.signal);
	} catch (error) {
		if (interruption.signal.aborted) {
			console.error(`${name}: stopped by ${interruption.signal.reason}`);
			process.exit(128 + constants.signals[interruption.signal.reason]);
		}
		console.error(`${name}: ${error.message}`);
		process.exit(1);
	}
	process.exit(0);
}
