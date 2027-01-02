import { parseArgs } from "node:util";

/**
 * Reads options that take a value, which choices limits for an option that it names. All are required but those that
 * defaults names. Prints the usage and exits 2 if the command line differs.
 */
export function readOptions(names, usage, choices = {}, defaults = {}) {
	try {
		const all = [...names, ...Object.keys(defaults)];
		const options = Object.fromEntries(all.map((name) => [name, { type: "string", default: defaults[name] }]));
		const { values } = parseArgs({ options });
		if (all.every((name) => values[name] && (choices[name]?.includes(values[name]) ?? true))) {
			return values;
		}
	} catch (error) {
		console.error(error.message);
	}
	console.error(`usage: ${usage}`);
	return process.exit(2);
}
