// Package telemetry provides OpenTelemetry-based logging and tracing for CRTC
package telemetry

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// TraceEntry represents a single trace/span entry
type TraceEntry struct {
	TraceID     string                 `json:"trace_id"`
	SpanID      string                 `json:"span_id"`
	ParentID    string                 `json:"parent_id,omitempty"`
	Operation   string                 `json:"operation"`
	StartTime   time.Time              `json:"start_time"`
	EndTime     time.Time              `json:"end_time,omitempty"`
	Duration    time.Duration          `json:"duration_ms,omitempty"`
	Status      string                 `json:"status"` // "ok", "error"
	Error       string                 `json:"error,omitempty"`
	Attributes  map[string]interface{} `json:"attributes,omitempty"`
	IsNetwork   bool                   `json:"is_network"`
}

// Tracer manages tracing and logging
type Tracer struct {
	mu       sync.Mutex
	entries  []TraceEntry
	logFile  *os.File
	logPath  string
	enabled  bool
	traceID  string
	spanSeq  int
}

// Span represents an active operation span
type Span struct {
	tracer    *Tracer
	entry     TraceEntry
	startTime time.Time
}

var (
	globalTracer *Tracer
	once         sync.Once
)

// Init initializes the global tracer
func Init(enabled bool) error {
	var initErr error
	once.Do(func() {
		globalTracer = &Tracer{
			enabled: enabled,
			traceID: generateID(),
		}

		if enabled {
			// Create log file in ~/.crtc/traces/
			homeDir, err := os.UserHomeDir()
			if err != nil {
				initErr = err
				return
			}

			traceDir := filepath.Join(homeDir, ".crtc", "traces")
			if err := os.MkdirAll(traceDir, 0755); err != nil {
				initErr = err
				return
			}

			// Create log file with timestamp
			timestamp := time.Now().Format("2006-01-02_15-04-05")
			logPath := filepath.Join(traceDir, fmt.Sprintf("trace_%s.jsonl", timestamp))

			f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
			if err != nil {
				initErr = err
				return
			}

			globalTracer.logFile = f
			globalTracer.logPath = logPath

			// Write session header
			header := map[string]interface{}{
				"type":       "session_start",
				"trace_id":   globalTracer.traceID,
				"start_time": time.Now().Format(time.RFC3339),
				"version":    "1.0.0",
			}
			data, _ := json.Marshal(header)
			f.Write(data)
			f.WriteString("\n")
		}
	})
	return initErr
}

// Close closes the tracer and flushes any pending data
func Close() error {
	if globalTracer == nil || globalTracer.logFile == nil {
		return nil
	}

	globalTracer.mu.Lock()
	defer globalTracer.mu.Unlock()

	// Write session end
	footer := map[string]interface{}{
		"type":     "session_end",
		"trace_id": globalTracer.traceID,
		"end_time": time.Now().Format(time.RFC3339),
	}
	data, _ := json.Marshal(footer)
	globalTracer.logFile.Write(data)
	globalTracer.logFile.WriteString("\n")

	return globalTracer.logFile.Close()
}

// StartSpan starts a new span for an operation
func StartSpan(ctx context.Context, operation string) (*Span, context.Context) {
	return StartSpanWithAttrs(ctx, operation, nil, false)
}

// StartNetworkSpan starts a span for a network operation
func StartNetworkSpan(ctx context.Context, operation string, attrs map[string]interface{}) (*Span, context.Context) {
	return StartSpanWithAttrs(ctx, operation, attrs, true)
}

// StartSpanWithAttrs starts a span with custom attributes
func StartSpanWithAttrs(ctx context.Context, operation string, attrs map[string]interface{}, isNetwork bool) (*Span, context.Context) {
	if globalTracer == nil || !globalTracer.enabled {
		return &Span{}, ctx
	}

	globalTracer.mu.Lock()
	globalTracer.spanSeq++
	spanID := fmt.Sprintf("%s-%d", globalTracer.traceID[:8], globalTracer.spanSeq)
	globalTracer.mu.Unlock()

	// Get parent span ID from context
	parentID := ""
	if parent := ctx.Value(spanKey{}); parent != nil {
		if ps, ok := parent.(*Span); ok && ps.entry.SpanID != "" {
			parentID = ps.entry.SpanID
		}
	}

	span := &Span{
		tracer:    globalTracer,
		startTime: time.Now(),
		entry: TraceEntry{
			TraceID:    globalTracer.traceID,
			SpanID:     spanID,
			ParentID:   parentID,
			Operation:  operation,
			StartTime:  time.Now(),
			Status:     "ok",
			Attributes: attrs,
			IsNetwork:  isNetwork,
		},
	}

	return span, context.WithValue(ctx, spanKey{}, span)
}

type spanKey struct{}

// End completes the span
func (s *Span) End() {
	if s.tracer == nil || !s.tracer.enabled {
		return
	}

	s.entry.EndTime = time.Now()
	s.entry.Duration = s.entry.EndTime.Sub(s.startTime)

	s.tracer.mu.Lock()
	defer s.tracer.mu.Unlock()

	s.tracer.entries = append(s.tracer.entries, s.entry)

	// Write to log file
	if s.tracer.logFile != nil {
		data, _ := json.Marshal(s.entry)
		s.tracer.logFile.Write(data)
		s.tracer.logFile.WriteString("\n")
	}
}

// SetError marks the span as having an error
func (s *Span) SetError(err error) {
	if s.tracer == nil || err == nil {
		return
	}
	s.entry.Status = "error"
	s.entry.Error = err.Error()
}

// SetAttribute adds an attribute to the span
func (s *Span) SetAttribute(key string, value interface{}) {
	if s.tracer == nil {
		return
	}
	if s.entry.Attributes == nil {
		s.entry.Attributes = make(map[string]interface{})
	}
	s.entry.Attributes[key] = value
}

// GetLogPath returns the current log file path
func GetLogPath() string {
	if globalTracer == nil {
		return ""
	}
	return globalTracer.logPath
}

// GetRecentTraces returns recent trace entries
func GetRecentTraces(limit int) []TraceEntry {
	if globalTracer == nil {
		return nil
	}

	globalTracer.mu.Lock()
	defer globalTracer.mu.Unlock()

	if len(globalTracer.entries) <= limit {
		result := make([]TraceEntry, len(globalTracer.entries))
		copy(result, globalTracer.entries)
		return result
	}

	result := make([]TraceEntry, limit)
	copy(result, globalTracer.entries[len(globalTracer.entries)-limit:])
	return result
}

// GetNetworkStats returns statistics about network operations
func GetNetworkStats() map[string]interface{} {
	if globalTracer == nil {
		return nil
	}

	globalTracer.mu.Lock()
	defer globalTracer.mu.Unlock()

	var totalNetwork, totalNetworkTime int64
	var slowest time.Duration
	var slowestOp string
	opCounts := make(map[string]int)
	opTimes := make(map[string]time.Duration)

	for _, e := range globalTracer.entries {
		if e.IsNetwork {
			totalNetwork++
			totalNetworkTime += int64(e.Duration)
			opCounts[e.Operation]++
			opTimes[e.Operation] += e.Duration

			if e.Duration > slowest {
				slowest = e.Duration
				slowestOp = e.Operation
			}
		}
	}

	avgTime := time.Duration(0)
	if totalNetwork > 0 {
		avgTime = time.Duration(totalNetworkTime / totalNetwork)
	}

	return map[string]interface{}{
		"total_requests":     totalNetwork,
		"total_time":         time.Duration(totalNetworkTime).String(),
		"avg_time":           avgTime.String(),
		"slowest_operation":  slowestOp,
		"slowest_time":       slowest.String(),
		"operations":         opCounts,
		"operation_times":    formatDurations(opTimes),
	}
}

func formatDurations(m map[string]time.Duration) map[string]string {
	result := make(map[string]string)
	for k, v := range m {
		result[k] = v.String()
	}
	return result
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// Convenience functions for common operations

// TraceFunc wraps a function call with tracing
func TraceFunc[T any](ctx context.Context, operation string, fn func(context.Context) (T, error)) (T, error) {
	span, ctx := StartSpan(ctx, operation)
	defer span.End()

	result, err := fn(ctx)
	if err != nil {
		span.SetError(err)
	}
	return result, err
}

// TraceNetworkFunc wraps a network function call with tracing
func TraceNetworkFunc[T any](ctx context.Context, operation string, attrs map[string]interface{}, fn func(context.Context) (T, error)) (T, error) {
	span, ctx := StartNetworkSpan(ctx, operation, attrs)
	defer span.End()

	result, err := fn(ctx)
	if err != nil {
		span.SetError(err)
	}
	return result, err
}
