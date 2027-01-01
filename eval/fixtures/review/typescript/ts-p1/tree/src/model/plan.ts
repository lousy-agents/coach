export const ACTIONS = ["move", "store", "donate", "leave"] as const;

export type Action = (typeof ACTIONS)[number];

export interface Box {
  readonly id: string;
  readonly room: string;
  readonly action: Action;
  readonly items: number;
}

export interface Plan {
  readonly name: string;
  readonly boxes: readonly Box[];
}

export class PlanError extends Error {}

export function parsePlan(text: string): Plan {
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch {
    throw new PlanError("the plan is not JSON");
  }
  if (!isRecord(value) || typeof value.name !== "string" || !Array.isArray(value.boxes)) {
    throw new PlanError("the plan needs a name and a list of boxes");
  }
  return { name: value.name, boxes: value.boxes.map(parseBox) };
}

function parseBox(value: unknown, index: number): Box {
  if (!isRecord(value) || typeof value.id !== "string" || typeof value.room !== "string") {
    throw new PlanError(`box ${index + 1} needs an id and a room`);
  }
  const action = ACTIONS.find((known) => known === value.action);
  if (action === undefined) {
    throw new PlanError(`box ${value.id} has an unknown action`);
  }
  if (typeof value.items !== "number" || !Number.isInteger(value.items) || value.items < 0) {
    throw new PlanError(`box ${value.id} needs a whole number of items`);
  }
  return { id: value.id, room: value.room, action, items: value.items };
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
