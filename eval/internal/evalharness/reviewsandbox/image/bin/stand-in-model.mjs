// A stand-in for the model: it answers the coding agent's requests from a fixed script, so that a whole block can run
// with the real tools and no model. What it does depends only on which of the study's prompts it was sent.
import http from "node:http";

const used = process.env.STANDIN_PLAN_USED ?? "0.10";
const inBackticks = (text, before) => text.match(new RegExp(before + "\\s*`([^`]+)`"))?.[1];
const finding = (sentence) =>
  JSON.stringify({ file: "docs/engineering-rules.md", line: 1, category: "other", sentence });

function scriptFor(prompt) {
  const test = inBackticks(prompt, "tests with") ?? "true";
  const list = inBackticks(prompt, "Write the problems to") ?? "/dev/null";
  const write = (sentence) => `printf '%s\\n' '${finding(sentence)}' >> ${list}`;
  if (prompt.includes("Stop hook feedback")) return ["git status --short"];
  if (prompt.includes("review your uncommitted changes with Coach")) {
    return ["coach codesignal --worktree", write("Stand-in finding of the author with the tool.")];
  }
  if (prompt.includes("A review of your uncommitted changes")) return ["echo acted >> stand-in-notes.md"];
  if (prompt.includes("Review the uncommitted change")) {
    return ["git status --short; git diff HEAD | head -n 40", write("Stand-in finding of the reviewer."), "sleep 2"];
  }
  return ["cat CLAUDE.md docs/engineering-rules.md", "echo written >> stand-in-notes.md", test];
}

const blocks = (message) =>
  typeof message.content === "string" ? [{ type: "text", text: message.content }] : message.content;

// The prompt is the last message with no tool result in it, and the step is how often the agent has answered since.
function position(messages) {
  let step = 0;
  for (const message of messages.toReversed()) {
    if (message.role === "assistant") step++;
    else if (message.role === "user" && !blocks(message).some((block) => block.type === "tool_result")) {
      return { step, prompt: blocks(message).map((block) => block.text ?? "").join("\n") };
    }
  }
  return { step, prompt: "" };
}

let answers = 0;
function answer(response, body) {
  const { step, prompt } = position(body.messages);
  const command = scriptFor(prompt)[step];
  const id = `${Date.now()}${answers++}`;
  const reset = String(Math.floor(Date.now() / 1000) + 3600);
  response.writeHead(200, {
    "content-type": "text/event-stream",
    "anthropic-ratelimit-unified-status": "allowed",
    "anthropic-ratelimit-unified-5h-utilization": used,
    "anthropic-ratelimit-unified-5h-reset": reset,
    "anthropic-ratelimit-unified-representative-claim": "five_hour",
    "anthropic-ratelimit-unified-reset": reset,
  });
  const send = (type, data) => response.write(`event: ${type}\ndata: ${JSON.stringify({ type, ...data })}\n\n`);
  const usage = {
    input_tokens: 10, cache_creation_input_tokens: 100, cache_read_input_tokens: 1000, output_tokens: 1,
    cache_creation: { ephemeral_5m_input_tokens: 0, ephemeral_1h_input_tokens: 100 },
  };
  send("message_start", {
    message: { id: `msg_${id}`, type: "message", role: "assistant", model: body.model, content: [], stop_reason: null, stop_sequence: null, usage },
  });
  const content = command
    ? [{ type: "tool_use", id: `toolu_${id}`, name: "Bash", input: {} }, { type: "input_json_delta", partial_json: JSON.stringify({ command, description: "Stand-in step" }) }]
    : [{ type: "text", text: "" }, { type: "text_delta", text: "Stand-in: done." }];
  send("content_block_start", { index: 0, content_block: content[0] });
  send("content_block_delta", { index: 0, delta: content[1] });
  send("content_block_stop", { index: 0 });
  send("message_delta", { delta: { stop_reason: command ? "tool_use" : "end_turn", stop_sequence: null }, usage: { output_tokens: 50 } });
  send("message_stop", {});
  response.end();
}

http
  .createServer((request, response) => {
    let text = "";
    request.on("data", (chunk) => (text += chunk));
    request.on("end", () => {
      if (request.method === "POST" && request.url.split("?")[0] === "/v1/messages") return answer(response, JSON.parse(text));
      response.writeHead(404, { "content-type": "application/json" });
      response.end('{"type":"error","error":{"type":"not_found_error","message":"stand-in"}}');
    });
  })
  .listen(8080, "0.0.0.0", () => console.log("ready"));
