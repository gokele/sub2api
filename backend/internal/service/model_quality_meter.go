// SEERCAT-CUSTOM(model-quality) — live counts for the administrator's probe, never billing.
package service

import (
	"context"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/tiktoken-go/tokenizer"
)

// Stream chunks are not token boundaries. Snapshot the append-only text and
// count outside the HTTP reader. Only numbers reach the store and the SSE client.
type modelQualityMeter struct {
	mu         sync.Mutex
	text       string
	usage      ModelQualityProgress
	stop, done chan struct{}
	counter    qualityTokenCounter
}

func newModelQualityMeter(ctx context.Context, model string, report func(ModelQualityProgress) error) *modelQualityMeter {
	m := &modelQualityMeter{stop: make(chan struct{}), done: make(chan struct{})}
	m.counter.model = model
	go func() {
		defer close(m.done)
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		var last ModelQualityProgress
		for {
			select {
			case <-ctx.Done():
				return
			case <-m.stop:
				return
			case <-tick.C:
				m.mu.Lock()
				text, p := m.text, m.usage
				m.mu.Unlock()
				if p.OutputTokens == 0 {
					p.EstimatedOutputTokens = m.counter.estimate(text)
				}
				if p != last && report(p) == nil {
					last = p
				}
			}
		}
	}()
	return m
}

func (m *modelQualityMeter) observe(text string, out *ModelQualityOutput) {
	m.mu.Lock()
	m.text = text
	m.usage = ModelQualityProgress{
		TTFTMS: out.TTFTMS, InputTokens: out.InputTokens, OutputTokens: out.OutputTokens, ReasoningTokens: out.ReasoningTokens,
	}
	m.mu.Unlock()
}

// A failed stream can have received useful progress even though it must not
// publish any partial document. Join the reporter before the terminal save.
func (m *modelQualityMeter) finish(text string, out *ModelQualityOutput) {
	close(m.stop)
	<-m.done
	if out.OutputTokens == 0 {
		out.EstimatedOutputTokens = m.counter.estimate(text)
	}
}

// Commit only complete UTF-8 blocks. Keeping the last block open lets BPE
// combine adjacent deltas. Bound individual calls even for a long unbroken
// literal and discard the cache if a final snapshot replaces the deltas.
type qualityTokenCounter struct {
	model  string
	codec  tokenizer.Codec
	prefix string
	tokens int64
}

func (c *qualityTokenCounter) estimate(text string) int64 {
	if text == "" {
		return 0
	}
	if c.codec == nil {
		codec, err := openAIInputTokensCodecForModel(c.model)
		if err != nil {
			return 0
		}
		c.codec = codec
	}
	if !strings.HasPrefix(text, c.prefix) {
		c.prefix, c.tokens = "", 0
	}
	const blockSize = 1024
	for {
		tail := text[len(c.prefix):]
		n := min(len(tail), blockSize)
		for n < len(tail) && !utf8.RuneStart(tail[n]) {
			n--
		}
		count, err := c.codec.Count(tail[:n])
		if err != nil {
			return 0
		}
		if n == len(tail) {
			return c.tokens + int64(count)
		}
		c.prefix = text[:len(c.prefix)+n]
		c.tokens += int64(count)
	}
}
