package reviewrun_test

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

// The lines below have the fields and nesting that Claude Code 2.1.358 printed against a scripted server.

const model = "claude-opus-5-6"

func call(session string, output int) string {
	return strings.Join([]string{
		fmt.Sprintf(`{"type":"stream_event","session_id":%q,"parent_tool_use_id":null,"event":{"type":"message_start","message":{"model":%q,"usage":{"input_tokens":10,"cache_creation_input_tokens":100,"cache_read_input_tokens":1000,"output_tokens":1,"cache_creation":{"ephemeral_5m_input_tokens":0,"ephemeral_1h_input_tokens":100}}}}}`, session, model),
		fmt.Sprintf(`{"type":"assistant","session_id":%q,"message":{"model":%q,"usage":{"input_tokens":10,"output_tokens":1}}}`, session, model),
		fmt.Sprintf(`{"type":"stream_event","session_id":%q,"parent_tool_use_id":null,"event":{"type":"message_delta","usage":{"output_tokens":%d}}}`, session, output),
		fmt.Sprintf(`{"type":"stream_event","session_id":%q,"parent_tool_use_id":null,"event":{"type":"message_stop"}}`, session),
	}, "\n") + "\n"
}

func hookRun(session, id string, code int, message string) string {
	return fmt.Sprintf(`{"type":"system","subtype":"hook_started","hook_id":%q,"hook_name":"Stop","hook_event":"Stop","session_id":%q}`, id, session) + "\n" +
		fmt.Sprintf(`{"type":"system","subtype":"hook_response","hook_id":%q,"hook_name":"Stop","hook_event":"Stop","output":%q,"stdout":"","stderr":%q,"exit_code":%d,"outcome":"error","session_id":%q}`, id, message, message, code, session) + "\n"
}

// done is the result of a session that has made calls model calls in all, those of the sessions it continues included.
func done(session string, calls int) string {
	return fmt.Sprintf(`{"type":"result","subtype":"success","is_error":false,"api_error_status":null,"terminal_reason":"completed","stop_reason":"end_turn","num_turns":%d,"session_id":%q,"modelUsage":{%q:{"inputTokens":%d,"outputTokens":%d,"cacheReadInputTokens":%d,"cacheCreationInputTokens":%d,"cacheCreationEphemeral1hInputTokens":%d}}}`,
		calls, session, model, 10*calls, 50*calls, 1000*calls, 100*calls, 100*calls) + "\n"
}

func failed(subtype, terminal string, status string) string {
	return fmt.Sprintf(`{"type":"result","subtype":%q,"is_error":true,"api_error_status":%s,"terminal_reason":%q,"stop_reason":"stop_sequence","num_turns":1,"session_id":"s","modelUsage":{}}`, subtype, status, terminal) + "\n"
}

func planUsage(status string, used float64, resets int64, overage bool) string {
	return fmt.Sprintf(`{"type":"rate_limit_event","session_id":"s","rate_limit_info":{"status":%q,"resetsAt":%d,"rateLimitType":"five_hour","isUsingOverage":%t,"unifiedWindows":{"five_hour":{"utilization":%g,"resetsAt":%d},"seven_day":{"utilization":0.01,"resetsAt":%d}}}}`,
		status, resets, overage, used, resets, resets+600000) + "\n"
}

var exited = reviewrun.ExitCode{Known: true}

// diligent is an agent that does every job: it writes code, runs the hook where there is one, lists one problem, and
// acts on what it is told. It keeps count of its sessions the way Claude Code does.
type diligent struct {
	calls    map[string]int
	sessions int
	findings string
}

func newDiligent() *diligent {
	return &diligent{calls: map[string]int{}, findings: `{"file":"main.go","line":3,"category":"correctness","sentence":"Wrong."}` + "\n"}
}

func (d *diligent) work(_ context.Context, v visit, b *standInBox, events io.Writer) (reviewrun.ExitCode, error) {
	d.sessions++
	session := fmt.Sprintf("session-%d", d.sessions)
	total := d.calls[v.resume]
	say := func(line string) { fmt.Fprint(events, line) }
	turn := func() { total++; say(call(session, 50)) }

	turn()
	role := v.role()
	if role == "review" || role == "review_and_act" {
		b.files["/work/out/findings.jsonl"] = d.findings
		b.files["/work/out/line-times.txt"] = "2026-12-31T10:00:00Z 1\n"
	}
	if role != "review" {
		b.files["/work/repo/"+role+".txt"] = "by " + session
	}
	if role == "review_and_act" {
		b.files["/work/out/coach-runs.jsonl"] = `{"started_at":"2026-12-31T10:00:00.250Z","duration_ms":125,"exit_code":0,"output":"coach 0.18.0"}` + "\n"
	}
	if v.kind == reviewrun.WithHook {
		b.files["/work/out/hook-tree.txt"] = strings.Repeat("a", 64) + "\ntree at the hook\n"
		say(hookRun(session, "h1", 2, "coach found 1 new finding(s)\n"))
		turn()
		say(hookRun(session, "h2", 0, ""))
	}
	b.files["/work/session/projects/log.jsonl"] = "transcript of " + session
	d.calls[session] = total
	say(done(session, total))
	return exited, nil
}
