import { join } from "node:path";
import { fromToolVersions } from "../model/tool.ts";
import { readText } from "../stores/texts.ts";

export async function sync(folder: string): Promise<string[]> {
  const tools = fromToolVersions(await readText(join(folder, ".tool-versions")));
  return tools.map(({ name, version }) => `${name} ${version}`);
}
