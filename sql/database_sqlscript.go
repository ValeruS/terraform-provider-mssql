package sql

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/pkg/errors"
)

// DataBaseExecuteScript executes a SQL script in the specified database.
// The batches of the script are run in order on a single connection, so session state
// such as #temp tables and SET options is kept between them.
func (c *Connector) DataBaseExecuteScript(ctx context.Context, database string, script string) error {
	db, err := c.setDatabase(&database).db()
	if err != nil {
		return err
	}
	defer db.Close()

	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	for _, batch := range splitBatches(script) {
		if _, err := conn.ExecContext(ctx, batch); err != nil {
			return errors.Wrapf(err, "failed to execute batch: %s", truncateString(batch, 100))
		}
	}

	return nil
}

// goSeparator matches a batch separator line: GO, optionally followed by a repeat count and a comment.
var goSeparator = regexp.MustCompile(`(?i)^\s*GO(?:\s+(\d+))?\s*(?:--.*)?$`)

// splitBatches splits a SQL script into batches on GO lines. "GO n" runs the preceding batch n times.
func splitBatches(script string) []string {
	script = strings.ReplaceAll(script, "\r\n", "\n")

	var batches []string
	var currentBatch []string

	for _, line := range strings.Split(script, "\n") {
		match := goSeparator.FindStringSubmatch(line)
		if match == nil {
			currentBatch = append(currentBatch, line)
			continue
		}

		if batchContent := strings.TrimSpace(strings.Join(currentBatch, "\n")); batchContent != "" {
			count := 1
			if match[1] != "" {
				if n, err := strconv.Atoi(match[1]); err == nil && n > 0 {
					count = n
				}
			}
			for i := 0; i < count; i++ {
				batches = append(batches, batchContent)
			}
		}
		currentBatch = nil
	}

	if batchContent := strings.TrimSpace(strings.Join(currentBatch, "\n")); batchContent != "" {
		batches = append(batches, batchContent)
	}

	return batches
}

// truncateString truncates a string to the specified length and adds "..." if truncated
func truncateString(str string, length int) string {
	if len(str) <= length {
		return str
	}
	return str[:length] + "..."
}
