export type Node = string | number | boolean | null | Node[] | { [name: string]: Node };

export type Values = Readonly<Record<string, string>>;

export function parseValues(text: string): Values {
  const value: unknown = JSON.parse(text);
  if (typeof value !== "object" || value === null || Array.isArray(value)) throw new Error("values are a JSON object");
  for (const [name, item] of Object.entries(value)) {
    if (typeof item !== "string") throw new Error(`the value of "${name}" is not a text`);
  }
  return value as Values;
}
