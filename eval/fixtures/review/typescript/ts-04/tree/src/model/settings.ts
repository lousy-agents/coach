export interface Settings {
  readonly office?: string;
}

export function parseSettings(text: string): Settings {
  const value: unknown = JSON.parse(text);
  if (typeof value !== "object" || value === null || Array.isArray(value)) throw new Error("settings are a JSON object");
  for (const [name, setting] of Object.entries(value)) {
    if (name !== "office") throw new Error(`unknown setting "${name}"`);
    if (typeof setting !== "string" || setting === "") throw new Error(`setting "${name}" needs a name`);
  }
  return value as Settings;
}
