package checks

import (
	"context"
	"slices"
	"strings"
	"sync"

	pb "cloud.google.com/go/spanner/apiv1/spannerpb"
	"google.golang.org/grpc"
)

// Only the current read is recorded. Values are small enough that no slot
// spans messages. Count values on the wire independently of the Go decoder.
type traceKey struct{}
type trace struct {
	mu    sync.Mutex
	calls []rpc
}
type rpc struct {
	method, table, index string
	columns, fields      []string
	slots                int
}
type stream struct {
	grpc.ClientStream
	trace *trace
	index int
}

func observeRead(ctx context.Context, d *grpc.StreamDesc, cc *grpc.ClientConn, method string, next grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
	s, err := next(ctx, d, cc, method, opts...)
	tr, _ := ctx.Value(traceKey{}).(*trace)
	if err != nil || tr == nil || !(strings.HasSuffix(method, "/StreamingRead") || strings.HasSuffix(method, "/ExecuteStreamingSql")) {
		return s, err
	}
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.calls = append(tr.calls, rpc{method: method[strings.LastIndex(method, "/")+1:]})
	return &stream{s, tr, len(tr.calls) - 1}, nil
}

func (s *stream) SendMsg(m any) error {
	if req, ok := m.(*pb.ReadRequest); ok {
		s.trace.mu.Lock()
		r := &s.trace.calls[s.index]
		r.table, r.index, r.columns = req.Table, req.Index, slices.Clone(req.Columns)
		s.trace.mu.Unlock()
	}
	return s.ClientStream.SendMsg(m)
}

func (s *stream) RecvMsg(m any) error {
	err := s.ClientStream.RecvMsg(m)
	if part, ok := m.(*pb.PartialResultSet); ok && err == nil {
		s.trace.mu.Lock()
		defer s.trace.mu.Unlock()
		r := &s.trace.calls[s.index]
		for _, field := range part.GetMetadata().GetRowType().GetFields() {
			r.fields = append(r.fields, field.Name)
		}
		r.slots += len(part.Values)
	}
	return err
}
