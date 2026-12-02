package logger

import (
	"context"
	"io"
	"log"
	"testing"
)

// The recorder applies the recorded logger's filter, and a custom RecorderParamsFilter still runs.
func TestRecorderParamsFilter(t *testing.T) {
	original := RecorderParamsFilter
	t.Cleanup(func() { RecorderParamsFilter = original })
	hookCalls := 0
	RecorderParamsFilter = func(ctx context.Context, sql string, params ...interface{}) (string, []interface{}) {
		hookCalls++
		return sql, params
	}

	for _, parameterized := range []bool{true, false} {
		recorder := Recorder.New()
		recorder.Interface = New(log.New(io.Discard, "", 0), Config{ParameterizedQueries: parameterized})
		if _, params := recorder.ParamsFilter(context.Background(), "name = ?", "secret"); (len(params) == 0) != parameterized {
			t.Errorf("ParameterizedQueries %v: got params %v", parameterized, params)
		}
	}
	if hookCalls != 2 {
		t.Errorf("RecorderParamsFilter ran %d times, want 2", hookCalls)
	}
}
