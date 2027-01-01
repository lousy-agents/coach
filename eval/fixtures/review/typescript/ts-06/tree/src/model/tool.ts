export interface Tool {
  readonly name: string;
  readonly version: string;
}

export function fromToolVersions(text: string): Tool[] {
  return text
    .split("\n")
    .map((line) => line.replace(/#.*/, "").trim())
    .filter((line) => line !== "")
    .map((line) => {
      const [name = "", version] = line.split(/\s+/);
      if (version === undefined) throw new Error(`${name} has no version in .tool-versions`);
      return { name, version };
    });
}
