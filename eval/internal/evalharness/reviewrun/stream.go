package reviewrun

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// stream reads an agent's event stream as it arrives, and dates each event by the host's clock. It is an io.Writer, so
// that the agent's output can be copied into it.
type stream struct {
	now     func() time.Time
	changed func(*stream)

	partial   []byte
	session   string
	calls     []reviewrecords.Call
	callOpen  bool
	hooks     []reviewrecords.CoachRun
	openHooks map[string]int
	limits    *rateLimitInfo
	result    *streamEvent
	garbled   int
}

func newStream(now func() time.Time, changed func(*stream)) *stream {
	return &stream{
		now: now, changed: changed, openHooks: map[string]int{}, calls: []reviewrecords.Call{}, hooks: []reviewrecords.CoachRun{},
	}
}

func (s *stream) Write(data []byte) (int, error) {
	s.partial = append(s.partial, data...)
	for {
		line, rest, complete := bytes.Cut(s.partial, []byte("\n"))
		if !complete {
			return len(data), nil
		}
		s.partial = rest
		if line = bytes.TrimSpace(line); len(line) > 0 {
			s.line(line)
			s.changed(s)
		}
	}
}

func (s *stream) line(line []byte) {
	var event streamEvent
	if err := json.Unmarshal(line, &event); err != nil {
		s.garbled++
		return
	}
	if event.SessionID != "" {
		s.session = event.SessionID
	}
	switch event.Type {
	case "stream_event":
		s.api(event)
	case "system":
		s.hook(event)
	case "rate_limit_event":
		s.limits = event.RateLimitInfo
	case "result":
		s.result = &event
	}
}

// api takes a call's tokens from the stream of the call itself. The assistant events carry the count from the call's
// start, where the output is not known yet.
func (s *stream) api(event streamEvent) {
	var api apiEvent
	if err := json.Unmarshal(event.Event, &api); err != nil {
		s.garbled++
		return
	}
	switch api.Type {
	case "message_start":
		agent := "main"
		if event.ParentToolUseID != nil {
			agent = "subagent"
		}
		tokens := unknownTokens("stream_ended_early")
		if usage := api.Message.Usage; usage != nil {
			tokens = usage.tokens()
			tokens.Output = reviewrecords.Unknown[int64]("stream_ended_early")
		}
		s.calls = append(s.calls, reviewrecords.Call{At: s.now(), Model: api.Message.Model, Agent: agent, Tokens: tokens})
		s.callOpen = true
	case "message_delta":
		if s.callOpen && api.Usage != nil && api.Usage.OutputTokens != nil {
			s.calls[len(s.calls)-1].Tokens.Output = reviewrecords.Known(*api.Usage.OutputTokens)
		}
	case "message_stop":
		s.callOpen = false
	}
}

func (s *stream) hook(event streamEvent) {
	if event.HookEvent != "Stop" {
		return
	}
	switch event.Subtype {
	case "hook_started":
		s.openHooks[event.HookID] = len(s.hooks)
		s.hooks = append(s.hooks, reviewrecords.CoachRun{
			Trigger: "hook", StartedAt: s.now(),
			DurationMS: reviewrecords.Unknown[int64]("no_end_reported"), ExitCode: reviewrecords.Unknown[int64]("no_end_reported"),
		})
	case "hook_response":
		i, started := s.openHooks[event.HookID]
		if !started {
			s.garbled++
			return
		}
		run := &s.hooks[i]
		run.DurationMS = reviewrecords.Known(s.now().Sub(run.StartedAt).Milliseconds())
		if event.ExitCode != nil {
			run.ExitCode = reviewrecords.Known(*event.ExitCode)
		}
		run.Output = strings.TrimSpace(event.Stderr)
	}
}

func (u apiUsage) tokens() reviewrecords.Tokens {
	tokens := reviewrecords.Tokens{
		UncachedInput: reported(u.InputTokens), CacheWrite: reported(u.CacheWrite),
		CacheWrite1h: reviewrecords.Unknown[int64]("not_reported"),
		CacheRead:    reported(u.CacheRead), Output: reported(u.OutputTokens),
	}
	if u.CacheCreation != nil {
		tokens.CacheWrite1h = reported(u.CacheCreation.OneHour)
	}
	return tokens
}

func (u modelUsage) tokens() reviewrecords.Tokens {
	return reviewrecords.Tokens{
		UncachedInput: reported(u.InputTokens), CacheWrite: reported(u.CacheWrite), CacheWrite1h: reported(u.CacheWrite1h),
		CacheRead: reported(u.CacheRead), Output: reported(u.OutputTokens),
	}
}

func reported(value *int64) reviewrecords.Measured[int64] {
	if value == nil {
		return reviewrecords.Unknown[int64]("not_reported")
	}
	return reviewrecords.Known(*value)
}

func unknownTokens(reason string) reviewrecords.Tokens {
	unknown := reviewrecords.Unknown[int64](reason)
	return reviewrecords.Tokens{UncachedInput: unknown, CacheWrite: unknown, CacheWrite1h: unknown, CacheRead: unknown, Output: unknown}
}
