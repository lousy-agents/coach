import { itemLine, parseCargoList } from "../model/cargo.ts";
import { readList } from "../stores/lists.ts";

export async function show(path: string): Promise<string[]> {
  return parseCargoList(await readList(path)).items.map(itemLine);
}
