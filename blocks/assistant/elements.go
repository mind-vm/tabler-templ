package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"strconv"
	"strings"
	"time"
)

// AttachOptions turn the composer's attachments on (ConversationProps.Attach). The files are sent
// one of two ways, chosen by Upload:
//
//   - Upload empty: once files are attached, the run is posted as multipart/form-data instead of JSON.
//     The part "payload" holds the same JSON object a run always has (message, sessionId, model, extras)
//     with "attachments": [{name, type, size}], and each file is a part "files". A message without files
//     is still posted as JSON, so one handler tells them apart by Content-Type.
//   - Upload set: each file is first posted to that URL as multipart/form-data (parts "file" and
//     "sessionId"); the JSON it answers with is merged into the file's entry of "attachments" in the
//     run, which stays JSON. Use it for large files, or to store them before the agent runs.
type AttachOptions struct {
	Accept   string // the file input's accept, e.g. "image/*,.pdf"; empty: any file
	MaxSize  int64  // bytes per file, checked in the page; 0: no limit (the server must check anyway)
	MaxFiles int    // files per message; 0: no limit
	Upload   string // see above
}

// Attachment is a file shown under a message: TurnWithFiles's files.
type Attachment struct {
	Name string
	Type string // MIME type; "image/…" with URL shows a preview
	Size int64
	URL  string // where the file can be seen, for the preview of an image
}

func (a Attachment) isImage() bool { return a.URL != "" && strings.HasPrefix(a.Type, "image/") }

// fileIcon picks the icon of a file's chip by its type and extension.
func fileIcon(name, typ string) string {
	ext := strings.ToLower(name[strings.LastIndex(name, ".")+1:])
	switch {
	case strings.HasPrefix(typ, "image/"):
		return "ti-photo"
	case typ == "application/pdf" || ext == "pdf":
		return "ti-file-type-pdf"
	case strings.HasPrefix(typ, "audio/"):
		return "ti-file-music"
	case strings.HasPrefix(typ, "video/"):
		return "ti-movie"
	case ext == "csv" || ext == "xlsx" || ext == "xls":
		return "ti-file-spreadsheet"
	case ext == "zip" || ext == "gz" || ext == "tar":
		return "ti-file-zip"
	case ext == "go" || ext == "js" || ext == "ts" || ext == "py" || ext == "json" || ext == "html":
		return "ti-file-code"
	case strings.HasPrefix(typ, "text/") || ext == "md" || ext == "txt":
		return "ti-file-text"
	}
	return "ti-file"
}

// FileSize writes a byte count for a chip: "812 B", "1.4 KB", "3.2 MB".
func FileSize(n int64) string {
	const k = 1024
	switch {
	case n < k:
		return strconv.FormatInt(n, 10) + " B"
	case n < k*k:
		return trimZero(float64(n)/k) + " KB"
	case n < k*k*k:
		return trimZero(float64(n)/(k*k)) + " MB"
	}
	return trimZero(float64(n)/(k*k*k)) + " GB"
}

func trimZero(f float64) string {
	return strings.TrimSuffix(strconv.FormatFloat(f, 'f', 1, 64), ".0")
}

// FormatDuration writes how long something took for Thinking's title: "12 s", "1 min 5 s".
func FormatDuration(d time.Duration) string {
	s := int(d.Round(time.Second) / time.Second)
	if s < 60 {
		return strconv.Itoa(s) + " s"
	}
	if s%60 == 0 {
		return strconv.Itoa(s/60) + " min"
	}
	return fmt.Sprintf("%d min %d s", s/60, s%60)
}

func formatElapsed(d time.Duration) string {
	return strconv.FormatFloat(d.Seconds(), 'f', 1, 64) + "s"
}

func taskStatusText(ctx context.Context, status string) string {
	t := T(ctx)
	switch status {
	case "running":
		return t.TaskRunning
	case "done":
		return t.TaskDone
	case "failed":
		return t.TaskFailed
	}
	return t.TaskPending
}

// StreamingProps are the text of an answer that is still being written.
type StreamingProps struct {
	// ID names the element Stream.Delta appends to; send the component under it.
	ID string
	// Text is what has been written when this is rendered.
	Text string
}

// Delta appends text to the streaming answer StreamingAnswer drew under id: the page adds it to the end
// of the text as it is, without Markdown. A Transcript does not record it; send the finished Answer
// (ModeSet) when the text is complete, which is what StreamText does.
func (s *Stream) Delta(id, text string) error {
	b, err := json.Marshal(map[string]any{"type": "delta", "args": map[string]string{"id": id, "text": text}})
	if err != nil {
		return err
	}
	return s.write(b)
}

// StreamText writes an answer piece by piece: a StreamingAnswer in slot, a Delta for each chunk, then the
// whole text as Answer (Markdown) in place of it. It returns the text. When ctx ends before the chunks do,
// the text so far is returned with the error and the streaming answer stays as it is.
//
//	text, err := s.StreamText(ctx, assistant.SlotAnswer, "answer-1", chunks)
func (s *Stream) StreamText(ctx context.Context, slot, id string, chunks iter.Seq[string]) (string, error) {
	if err := s.Send(ctx, slot, id, ModeSet, StreamingAnswer(StreamingProps{ID: id})); err != nil {
		return "", err
	}
	var all strings.Builder
	for c := range chunks {
		if err := ctx.Err(); err != nil {
			return all.String(), err
		}
		all.WriteString(c)
		if err := s.Delta(id, c); err != nil {
			return all.String(), err
		}
	}
	return all.String(), s.Send(ctx, slot, "", ModeSet, Answer(all.String()))
}
