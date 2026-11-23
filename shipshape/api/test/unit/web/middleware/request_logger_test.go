package middleware_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"shipshape/internal/web/middleware"
)

func logRecords(t *testing.T, buffer *bytes.Buffer) []map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(buffer.Bytes()))
	var records []map[string]any
	for {
		var record map[string]any
		err := decoder.Decode(&record)
		if err == io.EOF {
			return records
		}
		if err != nil {
			t.Fatal("invalid structured log")
		}
		records = append(records, record)
	}
}

func testLogger(buffer *bytes.Buffer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(buffer, &slog.HandlerOptions{Level: level}))
}

func TestRequestIDAndSafeFields(t *testing.T) {
	var buffer bytes.Buffer
	logger := testLogger(&buffer, slog.LevelInfo)
	mux := http.NewServeMux()
	mux.Handle("POST /projects/{id}", middleware.ErrorHandler(logger, func(w http.ResponseWriter, r *http.Request) error {
		if middleware.RequestID(r.Context()) == "" || middleware.RequestID(r.Context()) != w.Header().Get("X-Request-ID") {
			t.Error("request context and header IDs differ")
		}
		w.WriteHeader(201)
		_, err := w.Write([]byte("response-body-secret"))
		return err
	}))
	handler := middleware.RequestLogger(logger)(mux)
	request := httptest.NewRequest("POST", "/projects/path-secret?token=query-secret", strings.NewReader("request-body-secret"))
	request.Header.Set("Authorization", "Bearer authorization-secret")
	request.Header.Set("Cookie", "session=cookie-secret")
	request.Header.Set("User-Agent", "user-agent-secret")
	request.Header.Set("X-Request-ID", "caller-id-secret")
	request.RemoteAddr = "192.0.2.99:1234"
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	id := response.Header().Get("X-Request-ID")
	if id == "" || id == "caller-id-secret" {
		t.Fatal("caller request ID was trusted")
	}
	records := logRecords(t, &buffer)
	if len(records) != 1 {
		t.Fatal("expected one completion log")
	}
	record := records[0]
	if record["request_id"] != id || record["route"] != "/projects/{id}" || record["method"] != "POST" || record["status"] != float64(201) || record["bytes"] != float64(len("response-body-secret")) || record["dur_ms"].(float64) < 0 {
		t.Fatal("incorrect request metrics")
	}
	allowed := map[string]bool{"time": true, "level": true, "msg": true, "request_id": true, "route": true, "method": true, "status": true, "bytes": true, "dur_ms": true, "outcome": true}
	for field := range record {
		if !allowed[field] {
			t.Fatalf("unexpected log field %s", field)
		}
	}
	for _, secret := range []string{"path-secret", "query-secret", "authorization-secret", "cookie-secret", "user-agent-secret", "caller-id-secret", "request-body-secret", "response-body-secret", "192.0.2.99"} {
		if strings.Contains(buffer.String(), secret) {
			t.Fatal("sensitive request/response data appeared in logs")
		}
	}
	nextResponse := httptest.NewRecorder()
	handler.ServeHTTP(nextResponse, httptest.NewRequest("POST", "/projects/another", nil))
	if nextResponse.Header().Get("X-Request-ID") == id {
		t.Fatal("request IDs were reused")
	}
}

func TestUnknownPathsAndAutomaticRedirectsAreNotLogged(t *testing.T) {
	var buffer bytes.Buffer
	logger := testLogger(&buffer, slog.LevelInfo)
	mux := http.NewServeMux()
	handler := middleware.RequestLogger(logger)(mux)
	for _, path := range []string{"/unknown-secret", "/redirect-secret//tail?q=query-secret"} {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
	}
	records := logRecords(t, &buffer)
	if len(records) != 2 {
		t.Fatal("missing unmatched/redirect request log")
	}
	for _, record := range records {
		if record["route"] != "<unmatched>" {
			t.Fatal("unmatched request recorded an untrusted route")
		}
	}
	if strings.Contains(buffer.String(), "secret") {
		t.Fatal("unknown/redirect URL leaked into logs")
	}
}

func TestHealthyChecksAreDebugOnly(t *testing.T) {
	for _, tc := range []struct {
		level slog.Level
		want  int
	}{{slog.LevelInfo, 0}, {slog.LevelDebug, 1}} {
		var buffer bytes.Buffer
		logger := testLogger(&buffer, tc.level)
		mux := http.NewServeMux()
		mux.Handle("GET /healthz", middleware.ErrorHandler(logger, func(w http.ResponseWriter, r *http.Request) error { w.WriteHeader(200); return nil }))
		response := httptest.NewRecorder()
		middleware.RequestLogger(logger)(mux).ServeHTTP(response, httptest.NewRequest("GET", "/healthz", nil))
		if response.Header().Get("X-Request-ID") == "" || len(logRecords(t, &buffer)) != tc.want {
			t.Fatal("incorrect health logging level")
		}
	}
	// A health failure must still be visible at the default info level.
	var buffer bytes.Buffer
	logger := testLogger(&buffer, slog.LevelInfo)
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", middleware.ErrorHandler(logger, func(http.ResponseWriter, *http.Request) error { return errors.New("private-error-secret") }))
	middleware.RequestLogger(logger)(mux).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/healthz", nil))
	records := logRecords(t, &buffer)
	if len(records) != 2 || records[1]["status"] != float64(500) || records[1]["level"] != "ERROR" || strings.Contains(buffer.String(), "private-error-secret") {
		t.Fatal("health failure was hidden or leaked internal error text")
	}
}

type baseWriter struct {
	header        http.Header
	body          bytes.Buffer
	status        int
	informational []int
}

func (w *baseWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}
func (w *baseWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	if status >= 100 && status < 200 && status != 101 {
		w.informational = append(w.informational, status)
		return
	}
	w.status = status
}
func (w *baseWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	return w.body.Write(data)
}

type richWriter struct {
	*baseWriter
	flushed  bool
	deadline time.Time
}

func (w *richWriter) Flush() {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	w.flushed = true
}
func (w *richWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return nil, nil, http.ErrNotSupported
}
func (w *richWriter) Push(string, *http.PushOptions) error { return http.ErrNotSupported }
func (w *richWriter) CloseNotify() <-chan bool             { return make(chan bool) }
func (w *richWriter) ReadFrom(reader io.Reader) (int64, error) {
	data, err := io.ReadAll(reader)
	if err != nil || len(data) == 0 {
		return 0, err
	}
	n, err := w.Write(data)
	return int64(n), err
}
func (w *richWriter) SetWriteDeadline(deadline time.Time) error { w.deadline = deadline; return nil }

type readerOnly struct{ io.Reader }

func TestResponseWriterInterfacesArePreserved(t *testing.T) {
	for _, rich := range []bool{false, true} {
		base := &baseWriter{}
		var original http.ResponseWriter = base
		var extended *richWriter
		if rich {
			extended = &richWriter{baseWriter: base}
			original = extended
		}
		logger := slog.New(slog.NewTextHandler(io.Discard, nil))
		handler := middleware.RequestLogger(logger)(middleware.ErrorHandler(logger, func(w http.ResponseWriter, r *http.Request) error {
			_, flush := w.(http.Flusher)
			_, hijack := w.(http.Hijacker)
			_, push := w.(http.Pusher)
			_, closeNotify := w.(http.CloseNotifier)
			_, readerFrom := w.(io.ReaderFrom)
			if flush != rich || hijack != rich || push != rich || closeNotify != rich || readerFrom != rich {
				t.Error("optional writer interfaces changed")
			}
			if rich {
				deadline := time.Now().Add(time.Second)
				if err := http.NewResponseController(w).SetWriteDeadline(deadline); err != nil || !extended.deadline.Equal(deadline) {
					t.Error("ResponseController cannot unwrap writer")
				}
				if err := http.NewResponseController(w).Flush(); err != nil || !extended.flushed {
					t.Error("flush was not forwarded")
				}
			}
			_, err := io.Copy(w, readerOnly{strings.NewReader("copied")})
			return err
		}))
		handler.ServeHTTP(original, httptest.NewRequest("GET", "/", nil))
		if base.body.String() != "copied" || base.status != 200 {
			t.Fatal("wrapped writer changed response")
		}
	}
}

func TestResponseStatusAndByteAccounting(t *testing.T) {
	cases := []struct {
		name          string
		run           func(http.ResponseWriter)
		status, bytes int
	}{
		{"informational then final", func(w http.ResponseWriter) {
			w.WriteHeader(103)
			w.WriteHeader(201)
			w.WriteHeader(500)
			_, _ = w.Write([]byte("ok"))
		}, 201, 2},
		{"informational then implicit", func(w http.ResponseWriter) { w.WriteHeader(103); _, _ = w.Write([]byte("ok")); w.WriteHeader(500) }, 200, 2},
		{"protocol switch", func(w http.ResponseWriter) { w.WriteHeader(101) }, 101, 0},
		{"implicit then duplicate", func(w http.ResponseWriter) { _, _ = w.Write([]byte("ok")); w.WriteHeader(500) }, 200, 2},
		{"flush then duplicate", func(w http.ResponseWriter) { w.(http.Flusher).Flush(); w.WriteHeader(500) }, 200, 0},
		{"reader from", func(w http.ResponseWriter) { _, _ = io.Copy(w, readerOnly{strings.NewReader("copied")}) }, 200, 6},
		{"empty success", func(http.ResponseWriter) {}, 200, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buffer bytes.Buffer
			logger := testLogger(&buffer, slog.LevelInfo)
			base := &baseWriter{}
			writer := &richWriter{baseWriter: base}
			handler := middleware.RequestLogger(logger)(middleware.ErrorHandler(logger, func(w http.ResponseWriter, r *http.Request) error { tc.run(w); return nil }))
			handler.ServeHTTP(writer, httptest.NewRequest("GET", "/", nil))
			records := logRecords(t, &buffer)
			if len(records) != 1 || records[0]["status"] != float64(tc.status) || records[0]["bytes"] != float64(tc.bytes) || base.status != tc.status {
				t.Fatal("response metrics do not match the actual writer")
			}
		})
	}
}

type hijackWriter struct {
	baseWriter
	peer net.Conn
}

func (w *hijackWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, peer := net.Pipe()
	w.peer = peer
	return conn, bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn)), nil
}

func TestHijackedConnectionIsNotGivenAnExtraHTTPResponse(t *testing.T) {
	var buffer bytes.Buffer
	logger := testLogger(&buffer, slog.LevelInfo)
	writer := &hijackWriter{}
	handler := middleware.RequestLogger(logger)(middleware.ErrorHandler(logger, func(w http.ResponseWriter, r *http.Request) error {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			return err
		}
		return conn.Close()
	}))
	handler.ServeHTTP(writer, httptest.NewRequest("GET", "/", nil))
	if writer.peer != nil {
		_ = writer.peer.Close()
	}
	records := logRecords(t, &buffer)
	if writer.status != 0 || len(records) != 1 || records[0]["status"] != float64(0) || records[0]["outcome"] != "hijacked" {
		t.Fatal("hijacked transport was logged/written as an ordinary HTTP success")
	}
}

func TestPanicsPropagateWithSafeAbortedLog(t *testing.T) {
	var buffer bytes.Buffer
	logger := testLogger(&buffer, slog.LevelInfo)
	handler := middleware.RequestLogger(logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("panic-value-secret") }))
	propagated := false
	func() {
		defer func() { propagated = recover() != nil }()
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	}()
	records := logRecords(t, &buffer)
	if !propagated || len(records) != 1 || records[0]["status"] != float64(0) || records[0]["outcome"] != "aborted" || records[0]["level"] != "ERROR" {
		t.Fatal("panic was swallowed or logged as a success")
	}
	if strings.Contains(buffer.String(), "panic-value-secret") {
		t.Fatal("panic value leaked into request log")
	}
}

func TestConcurrentRequestIDs(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	handler := middleware.RequestLogger(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if middleware.RequestID(r.Context()) != w.Header().Get("X-Request-ID") {
			t.Error("concurrent context mismatch")
		}
		w.WriteHeader(204)
	}))
	ids := make(chan string, 40)
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest("GET", "/", nil))
			ids <- response.Header().Get("X-Request-ID")
		})
	}
	wg.Wait()
	close(ids)
	seen := map[string]bool{}
	for id := range ids {
		if id == "" || seen[id] {
			t.Fatal("concurrent requests shared an ID")
		}
		seen[id] = true
	}
}

func TestContextHelpersWithoutInstrumentation(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if middleware.RequestID(context.Background()) != "" || middleware.LoggerFromContext(context.Background(), logger) != logger {
		t.Fatal("unexpected fallback context behavior")
	}
}
