package tests_test

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/ormy-go/ormy"
	"github.com/ormy-go/ormy/logger"
	. "github.com/ormy-go/ormy/utils/tests"
)

// A logger with ParameterizedQueries must keep values out of the Scan log, as it does for Find.
func TestScanLogHonorsParameterizedQueries(t *testing.T) {
	var buf bytes.Buffer
	db := DB.Session(&ormy.Session{Logger: logger.New(log.New(&buf, "", 0), logger.Config{
		LogLevel:             logger.Info,
		ParameterizedQueries: true,
	})})

	var users []User
	if err := db.Model(&User{}).Where("name = ?", "scan_log_secret").Scan(&users).Error; err != nil {
		t.Fatalf("scan failed, got error %v", err)
	}
	if out := buf.String(); !strings.Contains(out, "users") || strings.Contains(out, "scan_log_secret") {
		t.Errorf("want the scan query logged without its values, got %q", out)
	}
}
