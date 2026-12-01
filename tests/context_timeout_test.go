package tests_test

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"github.com/ormy-go/ormy"
	. "github.com/ormy-go/ormy/utils/tests"
)

// ctxRecorder records the contexts that statements and transactions are started with.
type ctxRecorder struct {
	*sql.DB
	mu   sync.Mutex
	ctxs []context.Context
}

func (r *ctxRecorder) record(ctx context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ctxs = append(r.ctxs, ctx)
}

func (r *ctxRecorder) last() context.Context {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ctxs[len(r.ctxs)-1]
}

func (r *ctxRecorder) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	r.record(ctx)
	return r.DB.BeginTx(ctx, opts)
}

func (r *ctxRecorder) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	r.record(ctx)
	return r.DB.ExecContext(ctx, query, args...)
}

func (r *ctxRecorder) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	r.record(ctx)
	return r.DB.QueryContext(ctx, query, args...)
}

func (r *ctxRecorder) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	r.record(ctx)
	return r.DB.QueryRowContext(ctx, query, args...)
}

func timeoutSession(t *testing.T, txTimeout, stmtTimeout time.Duration) (*ormy.DB, *ctxRecorder) {
	sqlDB, err := DB.DB()
	if err != nil {
		t.Fatalf("failed to get sql.DB, got error %v", err)
	}
	db := DB.Session(&ormy.Session{Context: context.Background()})
	db.Config.DefaultTransactionTimeout = txTimeout
	db.Config.DefaultContextTimeout = stmtTimeout
	recorder := &ctxRecorder{DB: sqlDB}
	db.Statement.ConnPool = recorder
	return db, recorder
}

func TestDefaultTransactionTimeoutIsCancelled(t *testing.T) {
	t.Run("commit", func(t *testing.T) {
		db, recorder := timeoutSession(t, time.Hour, 0)
		tx := db.Begin()
		if err := tx.Commit().Error; err != nil {
			t.Fatalf("commit failed, got error %v", err)
		}
		if err := recorder.last().Err(); err != context.Canceled {
			t.Errorf("transaction context after Commit: got %v, want context.Canceled", err)
		}
	})

	t.Run("rollback", func(t *testing.T) {
		db, recorder := timeoutSession(t, time.Hour, 0)
		tx := db.Begin()
		if err := tx.Rollback().Error; err != nil {
			t.Fatalf("rollback failed, got error %v", err)
		}
		if err := recorder.last().Err(); err != context.Canceled {
			t.Errorf("transaction context after Rollback: got %v, want context.Canceled", err)
		}
	})

	t.Run("default transaction", func(t *testing.T) {
		db, recorder := timeoutSession(t, time.Hour, 0)
		if err := db.Create(GetUser("tx_timeout_default", Config{})).Error; err != nil {
			t.Fatalf("create failed, got error %v", err)
		}
		if err := recorder.ctxs[0].Err(); err != context.Canceled {
			t.Errorf("default transaction context after Create: got %v, want context.Canceled", err)
		}
	})
}

func TestDefaultContextTimeoutIsCancelled(t *testing.T) {
	t.Run("statement", func(t *testing.T) {
		db, recorder := timeoutSession(t, 0, time.Hour)
		var count int64
		if err := db.Model(&User{}).Count(&count).Error; err != nil {
			t.Fatalf("count failed, got error %v", err)
		}
		if err := recorder.last().Err(); err != context.Canceled {
			t.Errorf("statement context after Count: got %v, want context.Canceled", err)
		}
	})

	t.Run("reused statement", func(t *testing.T) {
		db, _ := timeoutSession(t, 0, time.Hour)
		query := db.Model(&User{}).Where("age > ?", 0)
		var count int64
		if err := query.Count(&count).Error; err != nil {
			t.Fatalf("count failed, got error %v", err)
		}
		var users []User
		if err := query.Find(&users).Error; err != nil {
			t.Errorf("a second call on the same statement failed, got error %v", err)
		}
	})

	t.Run("rows stay readable", func(t *testing.T) {
		db, _ := timeoutSession(t, 0, time.Hour)
		user := GetUser("ctx_timeout_rows", Config{})
		if err := db.Create(user).Error; err != nil {
			t.Fatalf("create failed, got error %v", err)
		}

		rows, err := db.Model(&User{}).Where("name = ?", user.Name).Select("id").Rows()
		if err != nil {
			t.Fatalf("rows failed, got error %v", err)
		}
		defer rows.Close()
		var id uint
		if !rows.Next() || rows.Scan(&id) != nil || id != user.ID {
			t.Errorf("rows were closed before they were read, err %v", rows.Err())
		}

		if err := db.Model(&User{}).Where("name = ?", user.Name).Select("id").Row().Scan(&id); err != nil || id != user.ID {
			t.Errorf("row was closed before it was read, got id %d, error %v", id, err)
		}
	})
}
