package tests_test

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/ormy-go/ormy"
	"github.com/ormy-go/ormy/logger"
	"github.com/ormy-go/ormy/utils/tests"
)

func TestQueryCounter(t *testing.T) {
	var logged bytes.Buffer
	db := DB.Session(&ormy.Session{Logger: logger.New(log.New(&logged, "", 0), logger.Config{LogLevel: logger.Warn})})
	var warnings []ormy.RepeatedQuery
	ctx := ormy.WithQueryCounterConfig(t.Context(), ormy.QueryCounterConfig{
		Threshold: 2,
		OnWarning: func(warning ormy.RepeatedQuery) {
			warnings = append(warnings, warning)
		},
	})
	find := func(db *ormy.DB, id int) {
		t.Helper()
		if err := db.Where("id = ?", id).Find(&[]tests.User{}).Error; err != nil {
			t.Fatal(err)
		}
	}

	for id := range 3 {
		find(db.WithContext(t.Context()), id)
		find(db.WithContext(ctx).Session(&ormy.Session{DryRun: true}), id)
	}
	for id := range 2 {
		find(db.WithContext(ctx), id)
	}
	find(db.WithContext(ormy.WithQueryCounter(ctx)), 30)
	if len(warnings) != 0 || logged.Len() != 0 {
		t.Fatalf("unexpected warning before exceeding the threshold: %v, %s", warnings, logged.String())
	}

	find(db.WithContext(ctx), 41)
	find(db.WithContext(ctx), 42)
	if len(warnings) != 1 || warnings[0].Count != 3 {
		t.Fatalf("expected one warning on the third query, got %v", warnings)
	}
	if strings.Contains(warnings[0].SQL, "41") || !strings.Contains(warnings[0].Caller, "query_counter_test.go:") {
		t.Fatalf("expected placeholder SQL and the caller location, got %+v", warnings[0])
	}
	if !strings.Contains(logged.String(), "Preload or Joins") {
		t.Fatalf("expected the logger to suggest eager loading, got %s", logged.String())
	}

	// Count goes through the query callbacks, while Row goes through the row callbacks.
	// Neither should share the previous SELECT's count.
	for range 2 {
		var count int64
		if err := db.WithContext(ctx).Model(&tests.User{}).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
	}
	var count int64
	if err := db.WithContext(ctx).Model(&tests.User{}).Select("count(*)").Row().Scan(&count); err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 2 || warnings[1].Count != 3 {
		t.Fatalf("expected a separate warning for the count query, got %v", warnings)
	}
}
