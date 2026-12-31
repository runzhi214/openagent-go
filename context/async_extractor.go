package context

import (
	"context"
	"sync"
	"time"

	openagent "github.com/yusheng-g/openagent-go"
)

// AsyncExtractor runs extraction in the background with a single worker:
// submissions are coalesced per user+conversation — the latest full
// message list replaces any queued job for the same user and session,
// while run deltas APPEND (a replacing drop would silently lose the
// earlier run's messages — correct for whole-transcript passes, fatal
// for incremental sync). N finished runs therefore produce one pass per
// conversation carrying every run's delta. Industry practice: write-heavy
// LLM extraction runs asynchronously (Mem0: extraction at write time,
// typically background) and must never delay the agent loop.
//
// The worker is bounded: one goroutine, one job at a time, 60s timeout
// per extraction, queue capacity 64 (a saturated backlog drops new
// submissions — extraction is best-effort). Callers build one shared
// instance per server (the kernel never constructs per-run workers).
type AsyncExtractor struct {
	inner Extractor

	mu        sync.Mutex
	pending   map[string]extractJob // key: scope.UserID+"/"+scope.SessionID
	queue     chan string           // conversation keys ready for extraction
	done      chan struct{}         // closed by Close to stop the worker
	closeOnce sync.Once
}

type extractJob struct {
	scope    ContextScope
	messages []openagent.Message
	runDelta []openagent.Message
}

// NewAsyncExtractor creates an extractor that submits to a background
// worker. A nil inner extractor yields a no-op.
func NewAsyncExtractor(inner Extractor) *AsyncExtractor {
	e := &AsyncExtractor{
		inner:   inner,
		pending: make(map[string]extractJob),
		queue:   make(chan string, 64),
		done:    make(chan struct{}),
	}
	go e.worker()
	return e
}

// SetModel updates the model on the inner LLMExtractor if present.
// Safe to call concurrently with Extract; the next background pass
// uses the new model.
func (e *AsyncExtractor) SetModel(m openagent.Model) {
	if e == nil {
		return
	}
	if llm, ok := e.inner.(*LLMExtractor); ok {
		llm.SetModel(m)
	}
}

// SetModelFn updates the model resolver on the inner LLMExtractor if
// present. Use this for dynamic model lookup (e.g. from a registry).
func (e *AsyncExtractor) SetModelFn(fn func() openagent.Model) {
	if e == nil {
		return
	}
	if llm, ok := e.inner.(*LLMExtractor); ok {
		llm.SetModelFn(fn)
	}
}

// Extract implements Extractor: enqueue (non-blocking, ~µs). The actual
// extraction runs on the background worker. Either payload may carry the
// job: whole-transcript extractors read messages, incremental sync
// extractors read runDelta — drop only when both are empty.
func (e *AsyncExtractor) Extract(ctx context.Context, scope ContextScope, messages []openagent.Message, runDelta []openagent.Message) {
	if e == nil || e.inner == nil || (len(messages) == 0 && len(runDelta) == 0) {
		return
	}
	key := scope.UserID + "/" + scope.SessionID
	e.mu.Lock()
	job, queued := e.pending[key]
	job.scope = scope
	job.messages = messages
	job.runDelta = append(job.runDelta, runDelta...)
	e.pending[key] = job
	if !queued {
		// First submission for this conversation: announce the key. A
		// saturated backlog drops the announcement — best-effort by design.
		select {
		case e.queue <- key:
		default:
		}
	}
	e.mu.Unlock()
}

// worker drains the queue and extracts the latest job per conversation.
func (e *AsyncExtractor) worker() {
	for {
		// Check shutdown first so a saturated queue cannot indefinitely
		// defer Close: the two-case select below would pick randomly when
		// both done and queue are ready.
		select {
		case <-e.done:
			return
		default:
		}
		select {
		case key := <-e.queue:
			e.mu.Lock()
			job, ok := e.pending[key]
			delete(e.pending, key)
			e.mu.Unlock()
			if !ok {
				continue
			}
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			e.inner.Extract(ctx, job.scope, job.messages, job.runDelta)
			cancel()
		case <-e.done:
			return
		}
	}
}

// Close stops the background worker (pending jobs are dropped, best-effort).
// It is safe to call more than once and on a nil receiver.
func (e *AsyncExtractor) Close() {
	if e == nil {
		return
	}
	e.closeOnce.Do(func() { close(e.done) })
}
