package ormy

import (
	"context"
	"errors"
	"sync"

	"github.com/ormy-go/ormy/utils"
)

const defaultQueryCounterThreshold = 10

// QueryCounterConfig configures warnings about repeated queries in a context.
type QueryCounterConfig struct {
	// Threshold is how many times a query may run before a warning is emitted.
	// Values less than one use the default of 10.
	Threshold int
	// OnWarning runs after the warning is sent to the configured logger. It may
	// be called concurrently for different queries. Tests can use it to record failures.
	OnWarning func(RepeatedQuery)
}

// RepeatedQuery describes a query that exceeded the configured threshold.
type RepeatedQuery struct {
	SQL    string // Statement SQL with placeholders, before variable substitution.
	Count  int
	Caller string // Source file and line, when available.
}

type queryCounterKey struct{}

type queryCounter struct {
	config QueryCounterConfig
	mu     sync.Mutex
	counts map[string]int
}

// WithQueryCounter starts counting queries in a context and its descendants.
// It warns once per query shape, when that shape runs for the eleventh time.
func WithQueryCounter(ctx context.Context) context.Context {
	return WithQueryCounterConfig(ctx, QueryCounterConfig{})
}

// WithQueryCounterConfig starts counting queries with a custom threshold or warning callback.
func WithQueryCounterConfig(ctx context.Context, config QueryCounterConfig) context.Context {
	if config.Threshold < 1 {
		config.Threshold = defaultQueryCounterThreshold
	}
	return context.WithValue(ctx, queryCounterKey{}, &queryCounter{
		config: config,
		counts: make(map[string]int),
	})
}

func warnRepeatedQuery(db *DB, stmt *Statement) {
	if db.DryRun || stmt.Context == nil || (db.Error != nil && !errors.Is(db.Error, ErrRecordNotFound)) {
		return
	}
	counter, ok := stmt.Context.Value(queryCounterKey{}).(*queryCounter)
	if !ok {
		return
	}

	query := stmt.SQL.String()
	count, warn := counter.record(query)
	if !warn {
		return
	}

	caller := utils.FileWithLineNum()
	db.Logger.Warn(stmt.Context, "ormy: possible N+1 query at %s repeated %d times in one context. Consider Preload or Joins.", caller, count)
	if notify := counter.config.OnWarning; notify != nil {
		notify(RepeatedQuery{SQL: query, Count: count, Caller: caller})
	}
}

func (c *queryCounter) record(query string) (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	count := c.counts[query]
	if count > c.config.Threshold {
		return count, false
	}
	count++
	c.counts[query] = count
	return count, count > c.config.Threshold
}
