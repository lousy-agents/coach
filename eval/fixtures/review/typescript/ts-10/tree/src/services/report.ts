import { type Alert, alertsFor, type Reading } from "../model/alert.ts";
import { isQuiet, readReadings } from "../stores/harbour.ts";

export async function report(folder: string): Promise<Alert[]> {
  if (await isQuiet(folder)) return [];
  return alertsFor(JSON.parse(await readReadings(folder)) as Reading[]);
}
