package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// PathsBulkSeq runs the bulk path search of PathsBulk on Forward's streaming route and gives each result to fn as it arrives.
// Published getPathsBulkSeq: POST /api/networks/{networkId}/paths-bulk-seq (PathSearchController.getPathsBulkSeq, which
// produces only application/json-seq, so the request accepts it). The body is RFC 7464 JSON text sequences: each result is an
// ASCII Record Separator, one JSON text and a Line Feed. A record is delivered as soon as its JSON text is complete, without
// waiting for the next record or the end of the body, and nothing is held beyond the record being read.
//
// The client's request timeout does not bound the stream as a whole. Until the first byte of the body (headers do not count)
// each attempt is bounded as PathsBulk bounds its whole response for the same options, because Forward writes nothing before
// its first result; after that the request timeout bounds each wait for the next byte, so a stream that stalls ends with an
// error even when ctx has no deadline. ctx bounds everything. The retry policy applies as for PathsBulk until the response
// starts; the request is never sent again after that, so a delivered record is never delivered twice. It stops at the first
// error fn returns or the first record that does not decode, returns that error and does not read the rest of the stream. A
// stream that ends cleanly with fewer results than queries is an error too, after the results that did arrive were delivered.
//
// Forward checks each query (a missing destination, a bad address) and answers a 400 for the whole request; this method
// checks only the number of queries and the options. Verified against Forward's published API files and source, not against a
// live Forward.
func (s *Networks) PathsBulkSeq(ctx context.Context, networkID string, queries []ports.PathQuery, options ports.PathBulkOptions, fn func(ports.PathBulkResult) error) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errors.New("forward: PathsBulkSeq needs a function to receive the results")
	}
	networkID, err := s.client.resolveNetworkID(networkID)
	if err != nil {
		return nil, err
	}
	if len(queries) == 0 || len(queries) > ports.MaxPathBulkQueries {
		return nil, fmt.Errorf("forward: a bulk path search takes 1 to %d queries, not %d", ports.MaxPathBulkQueries, len(queries))
	}
	if err := options.Validate(); err != nil {
		return nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, pathsBulkPath(networkID, "paths-bulk-seq", options), pathsBulkBody(queries, options))
	if err != nil {
		return nil, err
	}
	// Forward's handler produces only json-seq, and its refusals (400, 409) are JSON.
	req.Header.Set("Accept", "application/json-seq, application/json")
	req = markOperation(req, "Networks.PathsBulkSeq")

	var first, idle time.Duration
	if hc := s.client.httpClient; hc != nil && hc.Timeout > 0 {
		idle = hc.Timeout
		first = max(hc.Timeout, options.WorstCase())
	}
	resp, body, err := s.client.stream(req, first, idle)
	if err != nil {
		return resp, err
	}
	defer body.Close()
	delivered := 0
	err = readJSONSeq(ctx, body, func(record []byte) error {
		var result ports.PathBulkResult
		if err := json.Unmarshal(record, &result); err != nil {
			return fmt.Errorf("forward: decode paths-bulk-seq record: %w", err)
		}
		delivered++
		return fn(result)
	})
	// Forward can fail the search after the response has started, and the body may then end cleanly between two records.
	if err == nil && delivered < len(queries) {
		// A caller who cancelled as the body ended gets the cancellation, not a verdict about the stream.
		if err = ctx.Err(); err == nil {
			err = fmt.Errorf("forward: paths-bulk-seq: the stream ended after %d of %d results", delivered, len(queries))
		}
	}
	return resp, err
}

// readJSONSeq reads RFC 7464 JSON text sequences from r and calls deliver with each record's JSON text, in order, as soon as the
// text is complete: at the Line Feed that ends it, or, for a final record with no Line Feed, at the end of the body. A record
// that is not one complete JSON text when the next Record Separator or the end of the body arrives is an error. It stops at the
// first error, from r, from a record or from deliver, and returns it.
func readJSONSeq(ctx context.Context, r io.Reader, deliver func([]byte) error) error {
	const rs = 0x1e
	var record []byte
	pending := false // record holds bytes of a text not yet delivered
	flush := func(final bool) error {
		text := bytes.TrimSpace(record)
		record = record[:0]
		pending = false
		if len(text) == 0 {
			return nil
		}
		if !json.Valid(text) {
			if final {
				return errors.New("forward: paths-bulk-seq: the stream ended inside a record")
			}
			return errors.New("forward: paths-bulk-seq: a record is not one JSON text")
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		return deliver(text)
	}
	buf := make([]byte, 32*1024)
	for {
		n, readErr := r.Read(buf)
		for _, b := range buf[:n] {
			switch {
			case b == rs:
				if pending {
					if err := flush(false); err != nil {
						return err
					}
				}
				record = record[:0]
			case b == '\n' && pending:
				record = append(record, b)
				// The Line Feed ends a text that is complete; one inside a text (between its tokens) does not.
				if text := bytes.TrimSpace(record); len(text) > 0 && json.Valid(text) {
					if err := flush(false); err != nil {
						return err
					}
				}
			default:
				record = append(record, b)
				if !pending && !isJSONSpace(b) {
					pending = true
				}
			}
		}
		if readErr == io.EOF {
			if pending {
				return flush(true)
			}
			return nil
		}
		if readErr != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
			return fmt.Errorf("forward: read paths-bulk-seq stream: %w", readErr)
		}
	}
}

func isJSONSpace(b byte) bool { return b == ' ' || b == '\t' || b == '\r' || b == '\n' }

// stream sends req as do does (hooks, the browser CSRF token, the retry policy) and returns the response with its body open
// for the caller to read and close. An error status is returned as a typed *ports.ErrorResponse, its body read and closed.
//
// The client's own request timeout would cut the body while it is still arriving, so it is replaced: firstByte bounds each
// attempt until the first byte of the body arrives, and idle then bounds each wait for the next byte. Zero leaves that wait
// unbounded but for the request's context.
func (c *Client) stream(req *http.Request, firstByte, idle time.Duration) (*ports.Response, io.ReadCloser, error) {
	if c == nil {
		return nil, nil, errors.New("forward: client is nil")
	}
	started := time.Now()
	metadata := MetadataFromRequest(req)
	if browserRequestNeedsCSRF(req, metadata.AuthMode) {
		if err := c.attachBrowserCSRF(req); err != nil {
			return nil, nil, fmt.Errorf("forward: browser CSRF token: %w", err)
		}
	}
	clone := *c
	httpClient := http.Client{}
	if c.httpClient != nil {
		httpClient = *c.httpClient
	}
	base := httpClient.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	httpClient.Timeout = 0
	httpClient.Transport = &watchdogTransport{base: base, firstByte: firstByte, idle: idle}
	clone.httpClient = &httpClient

	c.emit(req.Context(), Event{Type: EventRequest, Method: req.Method, Path: req.URL.Path, Operation: metadata.Operation, AuthMode: metadata.AuthMode})
	resp, err := clone.send(req)
	if err != nil {
		c.emit(req.Context(), Event{Type: EventResponse, Method: req.Method, Path: req.URL.Path, Duration: time.Since(started), Err: errors.New("forward: transport error"), Operation: metadata.Operation, AuthMode: metadata.AuthMode})
		return nil, nil, fmt.Errorf("forward: send request: %w", err)
	}
	response := &ports.Response{Response: resp}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		defer resp.Body.Close()
		err := newErrorResponse(resp)
		c.emit(req.Context(), Event{Type: EventResponse, Method: req.Method, Path: req.URL.Path, StatusCode: resp.StatusCode, Duration: time.Since(started), Err: fmt.Errorf("forward: HTTP status %d", resp.StatusCode), Operation: metadata.Operation, AuthMode: metadata.AuthMode})
		return response, nil, err
	}
	c.emit(req.Context(), Event{Type: EventResponse, Method: req.Method, Path: req.URL.Path, StatusCode: resp.StatusCode, Duration: time.Since(started), Operation: metadata.Operation, AuthMode: metadata.AuthMode})
	return response, resp.Body, nil
}

// errStreamStalled is what a read of a streamed body answers once its watchdog fired.
var errStreamStalled = errors.New("forward: the response stream stalled")

// watchdogTransport bounds one attempt of a streamed request: until the first body byte by firstByte, measured from the start
// of the attempt, and then each wait for the next byte by idle. It cancels the attempt's own context when a bound passes, so a
// stalled read returns at once.
type watchdogTransport struct {
	base      http.RoundTripper
	firstByte time.Duration
	idle      time.Duration
}

func (t *watchdogTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx, cancel := context.WithCancel(req.Context())
	w := &watchdog{cancel: cancel}
	w.arm(t.firstByte)
	resp, err := t.base.RoundTrip(req.WithContext(ctx))
	if err != nil {
		w.stop()
		cancel()
		if w.fired.Load() {
			return nil, fmt.Errorf("%w: no response within %v: %w", errStreamStalled, t.firstByte, context.DeadlineExceeded)
		}
		return nil, err
	}
	resp.Body = &watchdogBody{body: resp.Body, w: w, firstByte: t.firstByte, idle: t.idle}
	return resp, nil
}

type watchdog struct {
	mu     sync.Mutex
	timer  *time.Timer
	fired  atomic.Bool
	cancel context.CancelFunc
}

func (w *watchdog) arm(d time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.timer != nil {
		w.timer.Stop()
		w.timer = nil
	}
	if d > 0 {
		w.timer = time.AfterFunc(d, func() {
			w.fired.Store(true)
			w.cancel()
		})
	}
}

func (w *watchdog) stop() { w.arm(0) }

type watchdogBody struct {
	body      io.ReadCloser
	w         *watchdog
	firstByte time.Duration
	idle      time.Duration
	started   bool // the first body byte has arrived
	closed    sync.Once
}

func (b *watchdogBody) Read(p []byte) (int, error) {
	if b.started {
		b.w.arm(b.idle)
	} // before the first byte, the bound armed when the attempt started keeps running
	n, err := b.body.Read(p)
	if n > 0 {
		b.started = true
	}
	if b.started {
		b.w.stop()
	}
	if err != nil && err != io.EOF && b.w.fired.Load() {
		bound, what := b.firstByte, "first byte"
		if b.started {
			bound, what = b.idle, "next byte"
		}
		err = fmt.Errorf("%w: no %s within %v: %w", errStreamStalled, what, bound, context.DeadlineExceeded)
	}
	return n, err
}

func (b *watchdogBody) Close() error {
	var err error
	b.closed.Do(func() {
		b.w.stop()
		err = b.body.Close()
		b.w.cancel()
	})
	return err
}
