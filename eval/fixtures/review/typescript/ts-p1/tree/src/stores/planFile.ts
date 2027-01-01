import { readFile } from "node:fs/promises";
import { parsePlan, type Plan } from "../model/plan.ts";

export async function readPlan(path: string): Promise<Plan> {
  return parsePlan(await readFile(path, "utf8"));
}
