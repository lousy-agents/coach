import { parseArgs } from "node:util";

/**
 * Reads options that are all required and take a value, which choices limits for an option that it names. Prints the
 * usage and exits 2 if the command line differs.
 */
export function readOptions(names, usage, choices = {}) {
	try {
		const options = Object.fromEntries(names.map((name) => [name, { type: "string" }]));
		const { values } = parseArgs({ options });
		if (names.every((name) => values[name] && (choices[name]?.includes(values[name]) ?? true))) {
			return values;
		}
	} catch (error) {
		console.error(error.message);
	}
	console.error(`usage: ${usage}`);
	return process.exit(2);
}
