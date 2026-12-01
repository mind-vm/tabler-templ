package locale_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/assistant"
	"github.com/mind-vm/tabler-templ/locale"
)

// The assistant's cases for the German sweep (see sweep_test.go): its chrome, steps, asks, result
// blocks and interactive cards, every text of kit.Messages.Assistant that shows up in them.
func init() {
	block := func(typ string, payload map[string]any) assistant.Block {
		return assistant.Block{Type: typ, Payload: payload, DOMID: "b", ChartID: "c"}
	}
	res := "done"
	sweepCases["assistant conversation"] = assistant.Conversation(assistant.ConversationProps{Run: "/run", Reply: "/reply",
		Models: []string{"m1", "m2"}})
	sweepCases["assistant turn"] = assistant.Turn("hi")
	sweepCases["assistant working"] = assistant.Working()
	sweepCases["assistant step running"] = assistant.Step(assistant.StepProps{ID: "s1", N: 1, Code: "x"})
	sweepCases["assistant step done"] = assistant.Step(assistant.StepProps{ID: "s2", N: 2, Code: "x", Result: &res})
	sweepCases["assistant step failed"] = assistant.Step(assistant.StepProps{ID: "s3", N: 3, Code: "x", Result: &res, Failed: true})
	sweepCases["assistant failure"] = assistant.Failure("boom")
	sweepCases["assistant usage"] = assistant.Usage(assistant.UsageProps{Steps: 3, Prompt: 10, Completion: 5, Blocks: 2})
	sweepCases["assistant ask confirm"] = assistant.Ask(assistant.AskRequest{RequestID: "r", InputType: "confirm", Message: "ok?"})
	sweepCases["assistant ask text"] = assistant.Ask(assistant.AskRequest{RequestID: "r", InputType: "text", Message: "name?"})
	sweepCases["assistant ask questions"] = assistant.Ask(assistant.AskRequest{RequestID: "r", InputType: "questions",
		Questions: []assistant.AskQuestion{{ID: "q", Question: "Which?", MultiSelect: true, AllowOther: true,
			Options: []assistant.AskOption{{Label: "A"}}}}})
	sweepCases["assistant thinking"] = assistant.Thinking(assistant.ThinkingProps{ID: "t", Duration: "4s"})
	sweepCases["assistant thinking running"] = assistant.Thinking(assistant.ThinkingProps{ID: "t", Running: true})
	sweepCases["assistant sources"] = assistant.Sources([]assistant.Source{{Title: "A", URL: "https://a.example/x"}})
	sweepCases["assistant follow-ups"] = assistant.FollowUps([]string{"More?"})
	sweepCases["assistant tool chips"] = assistant.ToolChips("tc", []assistant.ToolCall{{Name: "search"}, {Name: "edit"}})
	sweepCases["assistant block table empty"] = assistant.BlockView(block("table", map[string]any{"columns": []any{"a"}, "rows": []any{}}))
	sweepCases["assistant block table cut"] = assistant.BlockView(block("table", map[string]any{"columns": []any{"a"},
		"rows": []any{map[string]any{"a": 1234.5}}, "truncated": true, "totalRows": 99999.0}))
	sweepCases["assistant block stats"] = assistant.BlockView(block("stats", map[string]any{"items": []any{
		map[string]any{"label": "L", "value": 1234567.0, "delta": 0.1}, map[string]any{"label": "M", "value": 1.0, "delta": -0.1}}}))
	sweepCases["assistant block unknown"] = assistant.BlockView(block("nope", map[string]any{}))
	sweepCases["assistant block revised"] = assistant.BlockView(assistant.Block{Type: "markdown", DOMID: "b", Revised: true,
		Payload: map[string]any{"markdown": "x"}})
	sweepCases["assistant block code"] = assistant.BlockView(block("code", map[string]any{"code": "x", "language": "go"}))
	sweepCases["assistant block context"] = assistant.BlockView(block("context", map[string]any{
		"chunks": []any{map[string]any{"title": "c", "text": "t", "chars": 12.0}}}))
	sweepCases["assistant block screen"] = assistant.BlockView(block("screen", map[string]any{}))
	sweepCases["assistant block insights"] = assistant.BlockView(block("insights", map[string]any{"items": []any{
		map[string]any{"title": "a", "markdown": "x"}, map[string]any{"title": "b", "markdown": "y"}}}))
	sweepCases["assistant recommendation"] = assistant.RecommendationCard(assistant.Recommendation{ID: "r", Question: "q?",
		Text: "t", Confidence: 0.9, Options: []string{"x"}})
	sweepCases["assistant approval"] = assistant.ApprovalCard(assistant.Approval{ID: "a", Post: "/p", Questions: []assistant.AskQuestion{
		{ID: "q", Question: "Which?", Options: []assistant.AskOption{{Label: "A"}}, AllowOther: true}}})
	sweepCases["assistant diff"] = assistant.DiffCard(assistant.Diff{ID: "d", Post: "/p", Columns: []string{"c"}, Rows: []assistant.DiffRow{
		{ID: "1", Cells: []assistant.DiffCell{{Old: "a", New: "b"}}}, {ID: "2", State: "accepted"}, {ID: "3", State: "rejected"}}})
	sweepCases["assistant action fill"] = assistant.ActionCard(assistant.Action{ID: "a", Name: "n", Kind: assistant.ActionFill, Title: "T"})
	sweepCases["assistant action refused"] = assistant.ActionRefused("a", "n", "no")
}

// The same texts in the old way, WithTexts(assistant.German), and from the locale are one output.
func TestAssistantWithTextsEqualsLocale(t *testing.T) {
	c := assistant.Turn("hi")
	de := locale.With(context.Background(), locale.German)
	old := assistant.WithTexts(context.Background(), assistant.German)
	assert.Equal(t, renderIn(t, de, c), renderIn(t, old, c))
}

func TestAssistantEnglishStaysEnglish(t *testing.T) {
	out := renderIn(t, t.Context(), assistant.Usage(assistant.UsageProps{Steps: 3, Prompt: 10, Completion: 5, Blocks: 2}))
	require.Contains(t, out, "3 steps")
	assert.False(t, strings.Contains(out, "Schritte"))
}
