package filler

import (
	"fmt"
	"time"

	"github.com/schollz/progressbar/v3"
)

// ProgressTracker tracks progress across multiple tables
type ProgressTracker struct {
	totalTables  int
	currentTable int
	currentBar   *progressbar.ProgressBar
	startTime    time.Time
	tableStart   time.Time
	tableName    string
	verbose      bool
}

// NewProgressTracker creates a new progress tracker
func NewProgressTracker(totalTables int, verbose bool) *ProgressTracker {
	return &ProgressTracker{
		totalTables:  totalTables,
		currentTable: 0,
		startTime:    time.Now(),
		verbose:      verbose,
	}
}

// StartTable starts progress tracking for a table
func (p *ProgressTracker) StartTable(tableName string, rowCount int) {
	p.currentTable++
	p.tableName = tableName
	p.tableStart = time.Now()

	// Print table header
	fmt.Printf("\n[%d/%d] Filling table: %s (%d rows)\n",
		p.currentTable, p.totalTables, tableName, rowCount)

	// Create progress bar for this table
	p.currentBar = progressbar.NewOptions(rowCount,
		progressbar.OptionSetDescription(fmt.Sprintf("  %-20s", tableName)),
		progressbar.OptionSetWidth(40),
		progressbar.OptionShowCount(),
		progressbar.OptionShowIts(),
		progressbar.OptionSetItsString("rows"),
		progressbar.OptionThrottle(100*time.Millisecond),
		progressbar.OptionOnCompletion(func() {
			fmt.Println()
		}),
		progressbar.OptionSetRenderBlankState(true),
		progressbar.OptionSetPredictTime(true),
	)
}

// UpdateTable updates progress for the current table
func (p *ProgressTracker) UpdateTable(rowsInserted int) {
	if p.currentBar != nil {
		p.currentBar.Add(rowsInserted)
	}
}

// FinishTable completes progress tracking for the current table
func (p *ProgressTracker) FinishTable() {
	if p.currentBar != nil {
		p.currentBar.Finish()

		duration := time.Since(p.tableStart)
		if p.verbose {
			fmt.Printf("  ✓ Completed in %v\n", duration.Round(time.Millisecond))
		}
	}
}

// Finish completes the overall progress tracking
func (p *ProgressTracker) Finish() {
	totalDuration := time.Since(p.startTime)
	fmt.Printf("\n✓ All tables filled successfully in %v\n", totalDuration.Round(time.Millisecond))
}

// GetElapsedTime returns the elapsed time since start
func (p *ProgressTracker) GetElapsedTime() time.Duration {
	return time.Since(p.startTime)
}

// GetTableElapsedTime returns the elapsed time for the current table
func (p *ProgressTracker) GetTableElapsedTime() time.Duration {
	return time.Since(p.tableStart)
}
