package assistant

import (
	"context"
	"iter"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/locale"
)

func de() context.Context { return locale.With(context.Background(), locale.German) }

func renderCtx(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	out, err := Fragment(ctx, c)
	assert.NoError(t, err)
	return out
}

var styleOrScript = regexp.MustCompile(`(?s)<(style|script)[^>]*>.*?</(style|script)>`)

func TestConversationWithoutAttachIsAsBefore(t *testing.T) {
	out := styleOrScript.ReplaceAllString(renderCtx(t, context.Background(), Conversation(ConversationProps{Run: "/run"})), "")
	for _, no := range []string{"data-attach", "assistant-attachments", "assistant-drop", `type="file"`} {
		assert.NotContains(t, out, no)
	}
}

func TestConversationAttach(t *testing.T) {
	p := ConversationProps{Run: "/run", Attach: &AttachOptions{Accept: "image/*,.pdf", MaxSize: 1 << 20, MaxFiles: 3, Upload: "/up"}}
	out := styleOrScript.ReplaceAllString(renderCtx(t, context.Background(), Conversation(p)), "")
	for _, want := range []string{
		"data-attach", `data-upload="/up"`, `data-max-size="1048576"`, `data-max-files="3"`,
		`accept="image/*,.pdf"`, `data-attach-button`, `aria-label="Attach files"`, "ti-paperclip",
		`data-remove="Remove %s"`, `data-too-large="%s is larger than %s."`, "Drop files to attach them",
		`data-attachments`, `role="alert"`,
	} {
		assert.Contains(t, out, want)
	}
	assert.NotContains(t, out, "data-upload=\"\"")

	out = styleOrScript.ReplaceAllString(renderCtx(t, de(), Conversation(ConversationProps{Run: "/run", Attach: &AttachOptions{}})), "")
	for _, want := range []string{"Dateien anhängen", `data-remove="%s entfernen"`, "Dateien hier ablegen", `data-too-many="Höchstens %d Dateien."`} {
		assert.Contains(t, out, want)
	}
	assert.NotContains(t, out, "data-upload")
}

func TestAttachments(t *testing.T) {
	files := []Attachment{
		{Name: "report.pdf", Type: "application/pdf", Size: 1536},
		{Name: "<b>x</b>.png", Type: "image/png", Size: 12, URL: "/img/x.png"},
	}
	out := renderCtx(t, context.Background(), TurnWithFiles("Look", files))
	assert.Contains(t, out, "Look")
	assert.Contains(t, out, "ti-file-type-pdf")
	assert.Contains(t, out, "1.5 KB")
	assert.Contains(t, out, `<img class="assistant-file-thumb" src="/img/x.png"`)
	assert.Contains(t, out, "&lt;b&gt;x&lt;/b&gt;.png")
	assert.Contains(t, out, `aria-label="2 files attached"`)
	assert.Contains(t, renderCtx(t, de(), Attachments(files)), "2 Dateien angehängt")
	assert.NotContains(t, renderCtx(t, context.Background(), Turn("Look")), "assistant-files")
}

func TestFileSizeAndDuration(t *testing.T) {
	assert.Equal(t, "812 B", FileSize(812))
	assert.Equal(t, "1 KB", FileSize(1024))
	assert.Equal(t, "3.2 MB", FileSize(3355443))
	assert.Equal(t, "12 s", FormatDuration(12*time.Second+200*time.Millisecond))
	assert.Equal(t, "1 min 5 s", FormatDuration(65*time.Second))
	assert.Equal(t, "2 min", FormatDuration(2*time.Minute))
}

func TestThinkingLive(t *testing.T) {
	out := renderCtx(t, context.Background(), Thinking(ThinkingProps{ID: "t", Running: true, Elapsed: 3200 * time.Millisecond}))
	assert.Contains(t, out, "Thinking…")
	assert.Contains(t, out, `data-elapsed="3200"`)
	assert.Contains(t, out, "3.2s")

	done := renderCtx(t, context.Background(), Thinking(ThinkingProps{ID: "t", Took: 12 * time.Second}))
	assert.Contains(t, done, "Thought for 12 s")
	assert.NotContains(t, done, "data-elapsed")
	assert.NotContains(t, done, " open")
	assert.Contains(t, renderCtx(t, de(), Thinking(ThinkingProps{Took: 12 * time.Second})), "Nachgedacht für 12 s")
	assert.Contains(t, renderCtx(t, context.Background(), Thinking(ThinkingProps{Duration: "4s", Took: time.Hour})), "Thought for 4s")
}

func TestTaskListProgress(t *testing.T) {
	l := TaskList{ID: "tasks", Tasks: []Task{{Title: "a", Status: "done"}, {Title: "b", Status: "failed"}, {Title: "c", Status: "running"}, {Title: "d"}, {Title: "e", Status: "pending"}}}
	assert.Equal(t, 2, l.Finished())
	assert.InDelta(t, 40, l.Percent(), 0.001)

	plain := renderCtx(t, context.Background(), TaskListCard(l))
	assert.NotContains(t, plain, "assistant-tasks-progress", "off by default")
	assert.Contains(t, plain, `<span class="visually-hidden">Running:</span>`)
	assert.Contains(t, plain, `<span class="visually-hidden">Pending:</span>`)
	assert.Contains(t, plain, `role="list"`)

	l.ShowProgress = true
	on := renderCtx(t, context.Background(), TaskListCard(l))
	assert.Contains(t, on, "2 of 5")
	assert.Contains(t, on, "aria-valuenow")
	deOut := renderCtx(t, de(), TaskListCard(l))
	assert.Contains(t, deOut, "2 von 5")
	for _, w := range []string{"Erledigt:", "Fehlgeschlagen:", "Läuft:", "Offen:"} {
		assert.Contains(t, deOut, w)
	}

	// The tasks block takes it from its payload.
	b := Block{Type: "tasks", Payload: map[string]any{"progress": true, "tasks": []any{map[string]any{"title": "x", "status": "done"}}}}
	assert.Contains(t, renderIn(t, context.Background(), b), "1 of 1")
}

func TestStreamingAnswer(t *testing.T) {
	out := renderCtx(t, context.Background(), StreamingAnswer(StreamingProps{ID: "a1", Text: "Hel<lo"}))
	for _, want := range []string{`id="a1"`, `aria-live="polite"`, `aria-busy="true"`, "assistant-cursor", "Hel&lt;lo", "Answer is being written"} {
		assert.Contains(t, out, want)
	}
	assert.Contains(t, renderCtx(t, de(), StreamingAnswer(StreamingProps{ID: "a1"})), "Antwort wird geschrieben")
}

func TestStreamText(t *testing.T) {
	rec := httptest.NewRecorder()
	s := Open(rec)
	var tr Transcript
	s.Record(&tr)
	assert.NoError(t, s.Turn(context.Background(), "hi"))
	chunks := func() iter.Seq[string] { return slices.Values([]string{"Hello ", "**wor", "ld**"}) }
	text, err := s.StreamText(context.Background(), SlotAnswer, "a1", chunks())
	assert.NoError(t, err)
	assert.Equal(t, "Hello **world**", text)

	body := strings.NewReplacer(`\u003c`, "<", `\u003e`, ">", `\u0026`, "&").Replace(rec.Body.String())
	assert.Equal(t, 3, strings.Count(body, `"type":"delta"`))
	assert.Contains(t, body, `{"args":{"id":"a1","text":"**wor"},"type":"delta"}`)
	assert.Less(t, strings.Index(body, "assistant-stream"), strings.Index(body, `"type":"delta"`))
	assert.Less(t, strings.LastIndex(body, `"type":"delta"`), strings.LastIndex(body, `"mode":"set"`), "the finished answer comes last")
	assert.Contains(t, body, "<strong>world</strong>")

	// The transcript keeps the finished answer only.
	view := renderCtx(t, context.Background(), tr.View())
	assert.Contains(t, view, "<strong>world</strong>")
	assert.NotContains(t, view, "assistant-cursor")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = s.StreamText(ctx, SlotAnswer, "a2", chunks())
	assert.Error(t, err)
}

func TestAttachScriptCarriesTheProtocol(t *testing.T) {
	out := renderCtx(t, context.Background(), Script())
	for _, want := range []string{"data-attach-input", "'payload'", "'files'", "root.dataset.upload", "e.type === 'delta'", "data-elapsed"} {
		assert.Contains(t, out, strings.ReplaceAll(want, "data-elapsed", "elapsed"))
	}
}
