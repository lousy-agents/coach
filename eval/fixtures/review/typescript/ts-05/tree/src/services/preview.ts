import { type Node, parseValues, type Values } from "../model/document.ts";
import { readText } from "../stores/library.ts";

function fill(node: Node, values: Values): Node {
  if (typeof node === "string") return node.replaceAll(/\$\{(\w+)\}/g, (whole, name: string) => values[name] ?? whole);
  if (Array.isArray(node)) return node.map((item) => fill(item, values));
  if (typeof node === "object" && node !== null) return Object.fromEntries(Object.entries(node).map(([name, item]) => [name, fill(item, values)]));
  return node;
}

export async function preview(templatePath: string, valuesPath: string): Promise<string> {
  const values = { year: String(new Date().getFullYear()), sender: "The Print Room", ...parseValues(await readText(valuesPath)) };
  return JSON.stringify(fill(JSON.parse(await readText(templatePath)) as Node, values), null, 2);
}
