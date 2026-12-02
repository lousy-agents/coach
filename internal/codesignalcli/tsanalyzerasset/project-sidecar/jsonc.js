/**
 * Reads the JSON-with-comments a tsconfig file is: comments and trailing commas are allowed and a byte-order mark is
 * ignored. It returns undefined for text that is not an object, because the compiler reports a malformed config itself
 * when it opens the project; this reader only needs `references`.
 */
export function parseJsonc(text) {
    try {
        const parsed = JSON.parse(withoutTrailingCommas(withoutComments(text.replace(/^﻿/, ""))));
        return typeof parsed === "object" && parsed !== null && !Array.isArray(parsed) ? parsed : undefined;
    }
    catch {
        return undefined;
    }
}
function withoutComments(text) {
    let out = "";
    let i = 0;
    while (i < text.length) {
        const ch = text[i];
        if (ch === '"') {
            const end = endOfString(text, i);
            out += text.slice(i, end);
            i = end;
        }
        else if (ch === "/" && text[i + 1] === "/") {
            i = skipTo(text, i, "\n", 0);
        }
        else if (ch === "/" && text[i + 1] === "*") {
            i = skipTo(text, i + 2, "*/", 2);
        }
        else {
            out += ch;
            i += 1;
        }
    }
    return out;
}
function withoutTrailingCommas(text) {
    let out = "";
    let i = 0;
    while (i < text.length) {
        const ch = text[i];
        if (ch === '"') {
            const end = endOfString(text, i);
            out += text.slice(i, end);
            i = end;
        }
        else if (ch === "," && /^\s*[}\]]/.test(text.slice(i + 1))) {
            i += 1;
        }
        else {
            out += ch;
            i += 1;
        }
    }
    return out;
}
/** The index just past the string literal that starts at `start` (an unterminated literal runs to the end). */
function endOfString(text, start) {
    let i = start + 1;
    while (i < text.length && text[i] !== '"')
        i += text[i] === "\\" ? 2 : 1;
    return Math.min(i + 1, text.length);
}
/** The index of the first `marker` at or after `from`, plus `skip`, or the end of the text. */
function skipTo(text, from, marker, skip) {
    const at = text.indexOf(marker, from);
    return at === -1 ? text.length : at + skip;
}
//# sourceMappingURL=jsonc.js.map