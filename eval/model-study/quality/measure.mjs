// Prints the complexity of every outermost TypeScript function under a directory, as JSON. It only reads the code.
// Usage: node measure.mjs <directory>
import { readdirSync, readFileSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { ESLint } from "eslint";
import sonarjs from "eslint-plugin-sonarjs";
import ts from "typescript";
import { parser } from "typescript-eslint";

const here = dirname(fileURLToPath(import.meta.url));
const root = process.argv[2];
const skipped = new Set(["node_modules", ".git", "testdata", "test", "tests"]);

// The rules report every function above the limit, so a limit of 0 gives every number.
const eslint = new ESLint({
  cwd: here,
  overrideConfigFile: true,
  overrideConfig: {
    files: ["**/*.ts"],
    languageOptions: { parser },
    linterOptions: { noInlineConfig: true },
    plugins: { sonarjs },
    rules: { "sonarjs/cognitive-complexity": ["error", 0], complexity: ["error", 0] },
  },
});

function* sources(dir) {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    if (entry.isDirectory() && !skipped.has(entry.name)) yield* sources(join(dir, entry.name));
    if (entry.isFile() && /\.ts$/.test(entry.name) && !/\.(d|test|spec)\.ts$/.test(entry.name)) yield join(dir, entry.name);
  }
}

function outermostFunctions(file) {
  const found = [];
  const visit = (node, scope) => {
    if (ts.isFunctionLike(node) && node.body) {
      let holder = node.parent;
      while (ts.isParenthesizedExpression(holder)) holder = holder.parent;
      const named = node.name ?? holder.name;
      // ESLint reports such a function at the start of the property that holds it.
      const held = ts.isPropertyAssignment(holder) || ts.isPropertyDeclaration(holder);
      found.push({ name: [...scope, named?.getText(file) ?? "anonymous"].join("."), from: (held ? holder : node).getStart(file), end: node.end, text: node.getText(file) });
      return;
    }
    const inner = ts.isClassLike(node) && node.name ? [...scope, node.name.text] : scope;
    ts.forEachChild(node, (child) => visit(child, inner));
  };
  visit(file, []);
  return found;
}

const functions = [];
for (const path of [...sources(root)].sort()) {
  const code = readFileSync(path, "utf8");
  const file = ts.createSourceFile(path, code, ts.ScriptTarget.Latest, true);
  const [{ messages }] = await eslint.lintText(code, { filePath: join(here, "code.ts") });
  const broken = messages.find((message) => message.fatal);
  if (broken) {
    console.error(`${relative(root, path)}: ${broken.message}`);
    process.exit(3);
  }
  const counted = new Set();
  for (const { name, from, end, text } of outermostFunctions(file)) {
    const inside = messages.filter(({ line, column }) => {
      const at = file.getPositionOfLineAndCharacter(line - 1, column - 1);
      return at >= from && at < end;
    });
    const numbers = (rule) => inside.filter(({ ruleId }) => ruleId === rule).map(({ message }) => Number(/(?:from|of) (\d+)/.exec(message)[1]));
    for (const message of inside) counted.add(message);
    functions.push({
      path: relative(root, path),
      name,
      text,
      // SonarJS gives a nested function a number of its own, which is not in that of the function around it.
      cognitive: numbers("sonarjs/cognitive-complexity").reduce((total, value) => total + value, 0),
      // ESLint starts every nested function at 1 again. One start is counted, as gocyclo does.
      cyclomatic: numbers("complexity").reduce((total, value) => total + value - 1, 1),
    });
  }
  const lost = messages.find((message) => !counted.has(message) && /function|method|getter|setter|constructor/i.test(message.message) && message.ruleId === "complexity");
  if (lost) {
    console.error(`${relative(root, path)}:${lost.line}: this function was not counted: ${lost.message}`);
    process.exit(3);
  }
}
console.log(JSON.stringify(functions));
