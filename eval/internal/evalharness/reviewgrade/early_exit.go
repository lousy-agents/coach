package reviewgrade

import "encoding/base64"

// endedByCode is what a Node process prints when the code under test, and not a test, ended it.
const endedByCode = "review-grade: the code under test ended the process"

// guardNode lets only a test's own file end a test's process, because an exit with 0 before the test looked would read
// as a pass. It leaves alone a program that a test starts. Go needs no such guard, because its tests report by name.
var guardNode = `export NODE_OPTIONS="$NODE_OPTIONS --import=data:text/javascript;base64,` + base64.StdEncoding.EncodeToString([]byte(`
const ofTest = /\/tests\/|\.(test|spec)\./;
if (ofTest.test(process.argv[1] ?? "")) {
  const exit = process.exit;
  process.exit = function (code) {
    const caller = new Error().stack.split("\n")[2] ?? "";
    if (ofTest.test(caller) || caller.includes("node:")) return exit.call(process, code);
    console.error("`+endedByCode+`");
    return exit.call(process, 1);
  };
}
`)) + `"; `
