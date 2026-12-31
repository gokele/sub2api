// SEERCAT-CUSTOM(model-quality) — bounded, read-only decoding of model output.
package service

import (
	"bufio"
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tidwall/gjson"
)

const (
	modelQualityTextLimit  = 512 << 10
	modelQualityFrameLimit = 4 << 20
	modelQualityWireLimit  = 16 << 20
)

// The text is published only once a successful terminal event is seen. Do not
// turn an interrupted stream, refusal or token limit into a low quality score.
type modelQualityDecoder struct {
	out      *ModelQualityOutput
	started  time.Time
	text     strings.Builder
	finished bool
	chat     bool
	meter    *modelQualityMeter
}

func readModelQualityResponse(ctx context.Context, body io.Reader, start time.Time, out *ModelQualityOutput, report func(ModelQualityProgress) error) error {
	d := modelQualityDecoder{out: out, started: start}
	if report != nil {
		d.meter = newModelQualityMeter(ctx, out.UpstreamModel, report)
		defer func() { d.meter.finish(d.text.String(), out) }()
	}
	limited := &io.LimitedReader{R: body, N: modelQualityWireLimit}
	r := bufio.NewReader(limited)
	// Some relays ignore stream=true and/or return incorrect Content-Type.
	for {
		b, err := r.Peek(1)
		if err != nil {
			return errors.New("invalid_response")
		}
		if !strings.ContainsRune(" \r\n\t", rune(b[0])) {
			if b[0] == '{' {
				data, err := io.ReadAll(io.LimitReader(r, modelQualityFrameLimit+1))
				if err != nil {
					return errors.New("incomplete_response")
				}
				if len(data) > modelQualityFrameLimit {
					return errors.New("output_too_large")
				}
				if err := d.consume(string(data), "", false); err != nil {
					return err
				}
			} else if err := d.stream(r); err != nil {
				return err
			}
			break
		}
		_, _ = r.ReadByte()
	}
	if limited.N == 0 {
		return errors.New("output_too_large")
	}
	if !d.finished {
		return errors.New("incomplete_response")
	}
	if strings.TrimSpace(d.text.String()) == "" {
		return errors.New("empty_output")
	}
	out.Text = d.text.String()
	return nil
}

func (d *modelQualityDecoder) stream(r io.Reader) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 16<<10), modelQualityFrameLimit)
	var parser openAICompatSSEFrameParser
	size := 0
	for scanner.Scan() {
		line := scanner.Text()
		size += len(line)
		if size > modelQualityFrameLimit {
			return errors.New("output_too_large")
		}
		frame, ok := parser.AddLine(line)
		// Also tolerate gateways that send one JSON data line per event,
		// omitting the empty separator. Real multiline frames wait for it.
		if !ok && len(parser.dataLines) == 1 &&
			(parser.dataLines[0] == "[DONE]" || gjson.Valid(parser.dataLines[0])) {
			frame, ok = parser.Finish()
		}
		if line == "" || ok {
			size = 0
		}
		if !ok {
			continue
		}
		if err := d.consume(frame.Data, frame.EventType, true); err != nil {
			return err
		}
		if d.meter != nil {
			d.meter.observe(d.text.String(), d.out)
		}
		// Chat usage may follow its stop chunk before [DONE].
		if d.finished && (!d.chat || frame.Data == "[DONE]") {
			return nil
		}
	}
	if scanner.Err() != nil {
		return errors.New("incomplete_response")
	}
	if frame, ok := parser.Finish(); ok {
		return d.consume(frame.Data, frame.EventType, true)
	}
	return nil
}

func (d *modelQualityDecoder) appendText(text string) error {
	if d.text.Len()+len(text) > modelQualityTextLimit {
		return errors.New("output_too_large")
	}
	if text != "" && d.text.Len() == 0 && d.out.TTFTMS == 0 {
		d.out.TTFTMS = time.Since(d.started).Milliseconds()
		if d.out.TTFTMS < 1 {
			d.out.TTFTMS = 1
		}
	}
	d.text.WriteString(text)
	return nil
}

func (d *modelQualityDecoder) metadata(obj gjson.Result, kind string) {
	model := obj.Get("model").Str
	if model == "" {
		model = obj.Get("modelVersion").Str
	}
	if model != "" && len(model) <= 256 && !strings.ContainsAny(model, "\x00\r\n") {
		d.out.ResponseModel = model
	}
	u := obj.Get("usage")
	if u.IsObject() {
		d.out.InputTokens = slices.Max([]int64{d.out.InputTokens, u.Get("input_tokens").Int(), u.Get("prompt_tokens").Int()})
		// Anthropic can report a single placeholder output token in message_start,
		// before any text. Its cumulative output arrives in message_delta.
		if kind == "message_start" {
			return
		}
		d.out.OutputTokens = slices.Max([]int64{d.out.OutputTokens, u.Get("output_tokens").Int(), u.Get("completion_tokens").Int()})
		d.out.ReasoningTokens = slices.Max([]int64{d.out.ReasoningTokens, u.Get("output_tokens_details.reasoning_tokens").Int(), u.Get("completion_tokens_details.reasoning_tokens").Int()})
	}
	if g := obj.Get("usageMetadata"); g.IsObject() {
		d.out.InputTokens = slices.Max([]int64{d.out.InputTokens, g.Get("promptTokenCount").Int()})
		d.out.OutputTokens = slices.Max([]int64{d.out.OutputTokens, g.Get("candidatesTokenCount").Int()})
		d.out.ReasoningTokens = slices.Max([]int64{d.out.ReasoningTokens, g.Get("thoughtsTokenCount").Int()})
	}
}

func (d *modelQualityDecoder) consume(data, event string, streaming bool) error {
	if strings.TrimSpace(data) == "[DONE]" {
		if d.chat {
			d.finished = true
		}
		return nil
	}
	if !utf8.ValidString(data) || !gjson.Valid(data) {
		return errors.New("invalid_response")
	}
	obj := gjson.Parse(data)
	if !obj.IsObject() {
		return errors.New("invalid_response")
	}
	kind := obj.Get("type").Str
	// "message" is also the generic SSE event name. Only a JSON message
	// type denotes an Anthropic response, not the outer SSE envelope.
	if kind == "" && event != "message" {
		kind = event
	}
	if event == "error" || obj.Get("error").Type != gjson.Null {
		return errors.New("upstream_error")
	}
	if nested := obj.Get("response"); nested.IsObject() {
		obj = nested
	} else if kind == "message_start" {
		obj = obj.Get("message")
	}
	d.metadata(obj, kind)
	if obj.Get("error").Type != gjson.Null || obj.Get("promptFeedback.blockReason").Str != "" {
		return errors.New("upstream_error")
	}
	switch obj.Get("status").Str {
	case "failed", "cancelled", "canceled":
		return errors.New("upstream_error")
	case "incomplete":
		return errors.New("incomplete_response")
	}
	switch kind {
	case "response.failed", "response.cancelled", "response.canceled", "response.refusal.delta", "response.refusal.done", "error":
		return errors.New("upstream_error")
	case "response.incomplete":
		return errors.New("incomplete_response")
	case "response.output_text.delta":
		return d.appendText(obj.Get("delta").Str)
	case "response.output_text.done":
		if d.text.Len() == 0 {
			return d.appendText(obj.Get("text").Str)
		}
	case "response.output_item.done":
		// Some relays only put the message on the item event and omit it
		// from the completed snapshot. Still require the terminal event.
		if d.text.Len() == 0 && obj.Get("item.type").Str == "message" {
			for _, block := range obj.Get("item.content").Array() {
				if block.Get("type").Str == "output_text" {
					if err := d.appendText(block.Get("text").Str); err != nil {
						return err
					}
				}
			}
		}
	case "response.completed", "response.done", "response":
		return d.responses(obj)
	case "content_block_delta":
		if obj.Get("delta.type").Str == "text_delta" {
			return d.appendText(obj.Get("delta.text").Str)
		}
	case "message", "message_delta", "message_stop":
		stop := obj.Get("stop_reason").Str
		if kind == "message_delta" {
			stop = obj.Get("delta.stop_reason").Str
		}
		if stop != "" && stop != "end_turn" && stop != "stop_sequence" {
			return errors.New("incomplete_response")
		}
		if kind == "message" || kind == "message_stop" {
			d.finished = true
			for _, block := range obj.Get("content").Array() {
				if block.Get("type").Str == "text" {
					if err := d.appendText(block.Get("text").Str); err != nil {
						return err
					}
				}
			}
		}
	default:
		if choices := obj.Get("choices"); choices.IsArray() {
			d.chat = true
			choice := choices.Get("0")
			if stop := choice.Get("finish_reason").Str; stop != "" {
				if stop != "stop" {
					return errors.New("incomplete_response")
				}
				d.finished = true
			}
			if !streaming || choice.Get("message").IsObject() {
				d.finished = true
				return d.appendText(choice.Get("message.content").Str)
			}
			return d.appendText(choice.Get("delta.content").Str)
		}
		if candidate := obj.Get("candidates.0"); candidate.IsObject() {
			if reason := candidate.Get("finishReason").Str; reason != "" {
				if reason != "STOP" {
					return errors.New("incomplete_response")
				}
				d.finished = true
			}
			for _, part := range candidate.Get("content.parts").Array() {
				if !part.Get("thought").Bool() {
					if err := d.appendText(part.Get("text").Str); err != nil {
						return err
					}
				}
			}
			return nil
		}
		if !streaming {
			return d.responses(obj)
		}
	}
	return nil
}

func (d *modelQualityDecoder) responses(obj gjson.Result) error {
	if status := obj.Get("status").Str; status != "" && status != "completed" {
		return errors.New("incomplete_response")
	}
	d.finished = true
	// A completed snapshot repeats the deltas. Prefer it when present so
	// output from relays that suppress individual deltas is still complete.
	if full := extractOpenAIResponsesText([]byte(obj.Raw)); full != "" {
		d.text.Reset()
		return d.appendText(full)
	}
	return nil
}
