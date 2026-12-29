package checks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc/codes"
)

type row = map[string]any

func (tc testcase) seeds() ([]string, [][]any) {
	switch tc.Table {
	case "Items":
		return []string{"ParentId", "ItemId"}, [][]any{{"p3", "item-b"}, {"p1", "item-a"}, {"p2", "item-b"}, {"p4", "item-c"}}
	case "BigT", "Visit":
		var second any = int64(709)
		if strings.HasSuffix(tc.Case, "-nullable") {
			second = nil
		}
		if tc.Table == "BigT" {
			return []string{"Id", "K", "V"}, [][]any{{int64(31), int64(7), int64(101)}, {int64(42), int64(7), second}, {int64(5), int64(9), int64(-53)}, {int64(48), int64(14), int64(401)}}
		}
		return []string{"Id", "Tenant", "Tick", "Score"}, [][]any{{int64(31), int64(7), int64(12), int64(101)}, {int64(42), int64(7), int64(12), second}, {int64(5), int64(7), int64(17), int64(-53)}, {int64(48), int64(9), int64(12), int64(401)}}
	}
	panic("unexpected table")
}

func (tc testcase) keys(scope string) spanner.KeySet {
	if scope == "all" || scope == "empty" {
		return spanner.AllKeys()
	}
	var hit, miss, point spanner.Key
	switch tc.Table {
	case "Items":
		hit = spanner.Key{"item-b"}
		miss = spanner.Key{"item-zzz"}
		point = spanner.Key{"item-b", "p3"}
	case "BigT":
		hit = spanner.Key{int64(7)}
		miss = spanner.Key{int64(66)}
		point = spanner.Key{int64(7), int64(31)}
	case "Visit":
		hit = spanner.Key{int64(7), int64(12)}
		miss = spanner.Key{int64(66), int64(12)}
		point = spanner.Key{int64(7), int64(12), int64(31)}
	}
	switch scope {
	case "prefix":
		return hit.AsPrefix()
	case "missing":
		return miss.AsPrefix()
	case "declared":
		if strings.HasSuffix(tc.Case, "-pk") {
			return point
		}
		return hit
	case "with_pk":
		return point
	}
	panic("bad scope")
}

func unpack(v any) any {
	if n, ok := v.(spanner.NullInt64); ok {
		if !n.Valid {
			return nil
		}
		return n.Int64
	}
	return v
}

func readObjects(objects any) []row {
	rows := []row{}
	a := reflect.ValueOf(objects)
	if !a.IsValid() {
		return rows
	}
	for i := 0; i < a.Len(); i++ {
		v := a.Index(i).Elem()
		m := row{}
		for j := 0; j < v.NumField(); j++ {
			m[v.Type().Field(j).Tag.Get("spanner")] = unpack(v.Field(j).Interface())
		}
		rows = append(rows, m)
	}
	return rows
}

func seed(t *testing.T, ctx context.Context, c *spanner.Client, tc testcase) {
	t.Helper()
	cols, data := tc.seeds()
	var mutations []*spanner.Mutation
	for _, values := range data {
		mutations = append(mutations, spanner.Insert(tc.Table, cols, values))
	}
	_, err := c.Apply(ctx, mutations)
	requireOK(t, err)
}

func (tc testcase) wanted(scope, mode string, cols []string) []row {
	if scope == "empty" || scope == "missing" {
		return nil
	}
	names, data := tc.seeds()
	if scope != "all" {
		switch {
		case tc.Table == "Items":
			data = [][]any{data[0], data[2]} // p3 and p2
		case strings.HasSuffix(tc.Case, "-pk") && (scope != "prefix" || mode == "find"):
			data = data[:1]
		default:
			data = data[:2]
		}
	}
	var want []row
	for _, values := range data {
		r := row{}
		for i, col := range names {
			if slices.Contains(cols, col) {
				r[col] = values[i]
			} else if mode == "original" || mode == "reduced" {
				// No STORING in these readers. Unprojected int64 fields remain zero.
				r[col] = int64(0)
			}
		}
		want = append(want, r)
	}
	return want
}

func ordered(rows []row) []string {
	var values []string
	for _, r := range rows {
		b, err := json.Marshal(r)
		if err != nil {
			panic(err)
		}
		values = append(values, string(b))
	}
	slices.Sort(values)
	return values
}

// Each raw read decodes by position and independently tries the two name-based paths.
func raw(ctx context.Context, tx *spanner.ReadOnlyTransaction, tc testcase, keys spanner.KeySet, mode string, cols []string) ([]row, error) {
	var it *spanner.RowIterator
	if mode == "table" {
		it = tx.Read(ctx, tc.Table, keys, cols)
	} else {
		it = tx.ReadUsingIndex(ctx, tc.Table, tc.Index, keys, cols)
	}
	var rows []row
	err := it.Do(func(v *spanner.Row) error {
		if !slices.Equal(v.ColumnNames(), cols) {
			return fmt.Errorf("unexpected fields %v", v.ColumnNames())
		}
		typ := reflect.TypeOf(spanner.NullInt64{})
		if tc.Table == "Items" {
			typ = reflect.TypeOf("")
		}
		var dest []any
		for range cols {
			dest = append(dest, reflect.New(typ).Interface())
		}
		if err := v.Columns(dest...); err != nil {
			return err
		}
		r := row{}
		for i, col := range cols {
			x := unpack(reflect.ValueOf(dest[i]).Elem().Interface())
			if prev, ok := r[col]; ok && prev != x {
				return fmt.Errorf("duplicate %s has different values", col)
			}
			r[col] = x
		}
		name := cols[0]
		if len(tc.Duplicates) > 0 {
			name = tc.Duplicates[0]
		}
		var fields []reflect.StructField
		for _, col := range distinct(cols) {
			fields = append(fields, reflect.StructField{Name: col, Type: typ})
		}
		ptr := reflect.New(typ)
		record := reflect.New(reflect.StructOf(fields))
		byName := v.ColumnByName(name, ptr.Interface())
		byStruct := v.ToStruct(record.Interface())
		if mode == "direct" && len(tc.Duplicates) > 0 {
			if spanner.ErrCode(byName) != codes.FailedPrecondition || !strings.Contains(byName.Error(), "ambiguous column name") ||
				spanner.ErrCode(byStruct) != codes.InvalidArgument || !strings.Contains(byStruct.Error(), "duplicated field name") {
				return fmt.Errorf("expected ambiguous name and duplicate field errors, got %v and %v", byName, byStruct)
			}
		} else {
			if byName != nil || byStruct != nil || unpack(ptr.Elem().Interface()) != r[name] {
				return fmt.Errorf("name-based read of %s failed: %v, %v", name, byName, byStruct)
			}
			for i, f := range fields {
				if unpack(record.Elem().Field(i).Interface()) != r[f.Name] {
					return fmt.Errorf("wrong ToStruct value for %s", f.Name)
				}
			}
		}
		rows = append(rows, r)
		return nil
	})
	return rows, err
}

func exercise(t *testing.T, ctx context.Context, c *spanner.Client, tc testcase, scope, mode string) (int, bool) {
	t.Helper()
	trace := &trace{}
	ctx = context.WithValue(ctx, traceKey{}, trace)
	tx := c.Single()
	defer tx.Close()
	keys := tc.keys(scope)
	cols := tc.Columns
	if mode == "distinct" || mode == "reduced" {
		cols = distinct(cols)
	}
	if mode == "table" || mode == "find" {
		cols, _ = tc.seeds()
	}
	a := readers[tc.Case]
	var rows []row
	var err error
	if call := (map[string]runCall{"original": a.Read, "reduced": a.Reduced, "find": a.Find})[mode]; call != nil {
		var value any
		value, err = call(ctx, tx, keys)
		rows = readObjects(value)
		// yo wraps failures with its own status. Check the underlying client error.
		if cause := errors.Unwrap(err); cause != nil {
			err = cause
		}
	} else {
		rows, err = raw(ctx, tx, tc, keys, mode, cols)
	}
	trace.mu.Lock()
	defer trace.mu.Unlock()
	if len(trace.calls) != 1 {
		t.Fatalf("got %d read RPCs, error %v", len(trace.calls), err)
	}
	rpc := trace.calls[0]
	if mode == "find" {
		if rpc.method != "ExecuteStreamingSql" {
			t.Fatalf("Find used %s", rpc.method)
		}
	} else {
		idx := tc.Index
		if mode == "table" {
			idx = ""
		}
		if rpc.method != "StreamingRead" || rpc.table != tc.Table || rpc.index != idx || !slices.Equal(rpc.columns, cols) {
			t.Fatalf("unexpected read %+v", rpc)
		}
	}
	if scope == "with_pk" && !strings.HasSuffix(tc.Case, "-pk") {
		if spanner.ErrCode(err) != codes.FailedPrecondition || !strings.Contains(err.Error(), "Wrong number of key parts") ||
			len(rows) != 0 || rpc.slots != 0 {
			t.Fatalf("expected key-width failure without values, got %v, %v", rows, err)
		}
		return 0, true
	}
	requireOK(t, err)
	want := tc.wanted(scope, mode, cols)
	if !slices.Equal(ordered(rows), ordered(want)) {
		t.Fatalf("got %v, want %v", rows, want)
	}
	if !slices.Equal(rpc.fields, cols) || rpc.slots != len(want)*len(cols) {
		t.Fatalf("wire fields %v, slots %d, want %v x %d", rpc.fields, rpc.slots, cols, len(want))
	}
	return rpc.slots, false
}

func testYO(t *testing.T, ctx context.Context, server fixture) {
	calls, rejected := 0, 0
	for _, tc := range fixtures(t) {
		t.Run(tc.Case, func(t *testing.T) {
			// Fresh schemas isolate projection behavior from routing after name reuse.
			c := client(t, ctx, server.createDB(t, ctx, tc.Case, ddl(t, tc)))
			slots := map[string]int{}
			start, prevRejected := calls, rejected
			for _, scope := range []string{"empty", "all", "prefix", "declared", "with_pk", "missing"} {
				modes := []string{"original", "direct", "distinct"}
				if readers[tc.Case].Reduced != nil {
					modes = append(modes, "reduced")
				}
				if scope == "all" {
					seed(t, ctx, c, tc)
					modes = append(modes, "table")
				}
				if scope == "prefix" {
					modes = append(modes, "find")
				}
				for _, mode := range modes {
					t.Run(scope+"/"+mode, func(t *testing.T) {
						n, negative := exercise(t, ctx, c, tc, scope, mode)
						calls++
						if negative {
							rejected++
						}
						if scope == "all" {
							slots[mode] = n
						}
					})
				}
			}
			counts := strconv.Itoa(slots["original"])
			if len(tc.Duplicates) > 0 {
				counts += " -> " + strconv.Itoa(slots["reduced"])
			}
			failed := rejected - prevRejected
			observe("yo/"+tc.Case, "%d OK, %d rejected, %s slots", calls-start-failed, failed, counts)
		})
	}
	if calls != 218 || rejected != 25 {
		t.Fatalf("got %d calls and %d key-width rejections", calls, rejected)
	}
	t.Logf("yo v0.11.0: %d calls, %d successful, %d expected rejections", calls, calls-rejected, rejected)
}
