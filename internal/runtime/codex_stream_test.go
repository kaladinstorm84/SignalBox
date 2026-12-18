package runtime

import (
	"strings"
	"testing"
)

func TestCodexTokenReports(t *testing.T) {
	var reports []TokenUsage
	report := func(u TokenUsage) { reports = append(reports, u) }
	stream := newCodexOutputWriter(func(string) {})
	stream.onUsage = report
	if err := stream.consume([]byte(`{"type":"turn.completed","usage":{"input_tokens":7,"cached_input_tokens":5,"output_tokens":2}}`)); err != nil {
		t.Fatal(err)
	}
	call := &appServerCall{threadID: "mine", onUsage: report}
	call.notify(rpcMessage{Method: "thread/tokenUsage/updated", Params: []byte(`{"threadId":"mine","tokenUsage":{"total":{"inputTokens":7,"outputTokens":2,"cachedInputTokens":5,"totalTokens":9}}}`)})
	call.notify(rpcMessage{Method: "thread/tokenUsage/updated", Params: []byte(`{"threadId":"other","tokenUsage":{"total":{"inputTokens":777,"outputTokens":2}}}`)})
	if len(reports) != 2 {
		t.Fatalf("unexpected reports: %+v", reports)
	}
	for _, u := range reports {
		if u.Input != 7 || u.Output != 2 || u.Total != 9 || u.Cached == nil || *u.Cached != 5 {
			t.Fatalf("usage=%+v", u)
		}
	}
}

func TestCodexEventChunksAndMessageUpdates(t *testing.T) {
	var log strings.Builder
	writer := newCodexOutputWriter(func(text string) { log.WriteString(text) })
	events := "{\"type\":\"item.updated\",\"item\":{\"id\":\"m\",\"type\":\"agent_message\",\"text\":\"Hello\"}}\n" +
		"{\"type\":\"item.completed\",\"item\":{\"id\":\"m\",\"type\":\"agent_message\",\"text\":\"Hello world\"}}"
	for i := 0; i < len(events); i += 7 {
		end := i + 7
		if end > len(events) {
			end = len(events)
		}
		if _, err := writer.Write([]byte(events[i:end])); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.finish(); err != nil {
		t.Fatal(err)
	}
	if writer.output != "Hello world" || log.String() != "Hello world\n" {
		t.Fatalf("output = %q, log = %q", writer.output, log.String())
	}
}

func TestCodexEventErrorsAreNotSuccessfulOutput(t *testing.T) {
	for _, line := range []string{
		"not JSON\n",
		"{\"type\":\"turn.failed\",\"error\":{\"message\":\"provider unavailable\"}}\n",
	} {
		writer := newCodexOutputWriter(func(string) {})
		if _, err := writer.Write([]byte(line)); err == nil {
			t.Fatalf("invalid or failed event accepted: %q", line)
		}
		if err := writer.finish(); err == nil {
			t.Fatal("event error was lost")
		}
	}
}
