import { build } from "../services/build.ts";
import { preview } from "../services/preview.ts";

const USAGE = `usage: letterpress preview <template.json> <values.json>
       letterpress build <template.json> <values.json> <folder>`;

async function main([command, template, values, folder, ...extra]: string[]): Promise<number> {
  if (command === "preview" && template && values && !folder) {
    console.log(await preview(template, values));
    return 0;
  }
  if (command === "build" && template && values && folder && extra.length === 0) {
    console.log(await build(template, folder));
    return 0;
  }
  console.error(USAGE);
  return 2;
}

try {
  process.exitCode = await main(process.argv.slice(2));
} catch (error) {
  console.error("letterpress:", error instanceof Error ? error.message : error);
  process.exitCode = 1;
}
