export interface PotluckEvent {
  readonly title: string;
  readonly date: string;
  readonly dishes: readonly string[];
}

export function parseEvent(text: string): PotluckEvent {
  const value: unknown = JSON.parse(text);
  if (typeof value !== "object" || value === null) throw new Error("an event is a JSON object");
  const { title, date, dishes } = value as Record<string, unknown>;
  if (typeof title !== "string" || folderName(title) === "") throw new Error("an event needs a title with a letter or a digit");
  if (typeof date !== "string" || !/^\d{4}-\d{2}-\d{2}$/.test(date)) throw new Error("an event needs a date such as 2026-10-03");
  if (!Array.isArray(dishes) || !dishes.every((dish) => typeof dish === "string")) throw new Error("dishes is a list of names");
  return { title, date, dishes };
}

export function folderName(title: string): string {
  return title.toLowerCase().replaceAll(/[^a-z0-9]+/g, "-").replaceAll(/^-|-$/g, "");
}

export function menuText(event: PotluckEvent): string {
  return [`# ${event.title}`, "", event.date, "", ...event.dishes.map((dish) => `- [ ] ${dish}`), ""].join("\n");
}
