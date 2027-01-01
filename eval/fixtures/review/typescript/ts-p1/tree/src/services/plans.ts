import type { Plan } from "../model/plan.ts";
import { readPlan } from "../stores/planFile.ts";

export async function loadPlan(path: string): Promise<Plan> {
  return readPlan(path);
}

export function roomNames(plan: Plan): string[] {
  return [...new Set(plan.boxes.map((box) => box.room))];
}
