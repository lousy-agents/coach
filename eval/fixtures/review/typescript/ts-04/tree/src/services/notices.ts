import { parseClosures } from "../model/closure.ts";
import { parseSettings } from "../model/settings.ts";
import { readSettingsText, readText } from "../stores/files.ts";

export async function notices(closuresPath: string): Promise<string[]> {
  const settingsText = await readSettingsText();
  const { office = "Harbour office" } = settingsText === null ? {} : parseSettings(settingsText);
  const closures = parseClosures(await readText(closuresPath)).sort((a, b) => a.from.getTime() - b.from.getTime());
  return closures.map(({ harbour, from, reason }) => `${office}: ${harbour} is closed from ${from.toISOString()} (${reason})`);
}
