package fejkdata

import (
	"errors"
	"runtime"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/drawstate"
)

func TestWriteDrawsOnWorkersOnlyARunOfMoreThanOneBatch(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))
	for count, want := range map[int]int64{1: 0, rowBatch + 1: 0, rowBatch + 2: rowBatch + 1} {
		rows := rowRun{state: drawstate.New(1, time.Time{}), count: count}
		var onWorkers atomic.Int64
		written := 0
		err := rows.write(func(s *drawstate.State, _ int) (row, error) {
			if s != rows.state {
				onWorkers.Add(1)
			}
			return row{}, nil
		}, func(row) error {
			written++
			return nil
		})
		if err != nil || written != count {
			t.Fatalf("a run of %d rows wrote %d, %v", count, written, err)
		}
		if got := onWorkers.Load(); got != want {
			t.Errorf("a run of %d rows drew %d of them on workers, want %d", count, got, want)
		}
	}
}

// countingRows is a run of count rows on a state that already counted to 5, and a draw whose row
// prints its number and the next {seq()}, and one more {seq()} in each row that twice names.
// onWorkers counts the rows drawn on another state than the run's.
func countingRows(count int, twice func(i int) bool) (rows rowRun, draw func(*drawstate.State, int) (row, error), onWorkers *atomic.Int64) {
	rows = rowRun{state: drawstate.New(1, time.Time{}), seed: 9, count: count}
	for range 5 {
		rows.state.Seq("")
	}
	onWorkers = &atomic.Int64{}
	return rows, func(s *drawstate.State, i int) (row, error) {
		if s != rows.state {
			onWorkers.Add(1)
		}
		line := strconv.Itoa(i) + ":" + strconv.FormatUint(s.Seq(""), 10)
		if twice(i) {
			line += "+" + strconv.FormatUint(s.Seq(""), 10)
		}
		return row{line: line}, nil
	}, onWorkers
}

func linesOf(t *testing.T, rows rowRun, draw func(*drawstate.State, int) (row, error)) []string {
	t.Helper()
	var lines []string
	if err := rows.write(draw, func(r row) error {
		lines = append(lines, r.line)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return lines
}

func TestWriteDrawsRowsThatCountAlikeOnWorkers(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))
	rows, draw, onWorkers := countingRows(3000, func(int) bool { return false })
	lines := linesOf(t, rows, draw)
	for i, line := range lines {
		if want := strconv.Itoa(i) + ":" + strconv.Itoa(i+6); line != want {
			t.Fatalf("row %d = %q, want %q: its {seq()} counts on from 5 by its row number", i, line, want)
		}
	}
	if len(lines) != 3000 || onWorkers.Load() != 2999 {
		t.Fatalf("%d rows, %d of them drawn on workers; want 3000, and every row after the first on workers", len(lines), onWorkers.Load())
	}
	if got := rows.state.Seq(""); got != 3006 {
		t.Fatalf("after 3000 rows from 5, the next {seq()} = %d, want 3006", got)
	}
}

func TestWriteCountsARowThatCountsApartAsOneCPUDoes(t *testing.T) {
	for name, twice := range map[string]func(int) bool{
		"the first row":  func(i int) bool { return i == 0 },
		"a later row":    func(i int) bool { return i == 1000 },
		"every row":      func(int) bool { return true },
		"every other":    func(i int) bool { return i%2 == 1 },
		"the last batch": func(i int) bool { return i == 2999 },
	} {
		old := runtime.GOMAXPROCS(1)
		rows, draw, _ := countingRows(3000, twice)
		one := linesOf(t, rows, draw)
		next := rows.state.Seq("")
		runtime.GOMAXPROCS(8)
		rows, draw, _ = countingRows(3000, twice)
		if got := linesOf(t, rows, draw); !slices.Equal(got, one) {
			t.Errorf("%s counts twice: 8 CPUs drew other rows than 1", name)
		}
		if got := rows.state.Seq(""); got != next {
			t.Errorf("%s counts twice: after the run the next {seq()} = %d on 8 CPUs and %d on 1", name, got, next)
		}
		runtime.GOMAXPROCS(old)
	}
}

func TestARowReaderStoppedDrawsTheRowsItWouldHave(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))
	rows, draw, _ := countingRows(3000, func(int) bool { return false })
	want := linesOf(t, rows, draw)
	rows, draw, onWorkers := countingRows(3000, func(int) bool { return false })
	reader := rows.reader(draw)
	for i := range 3010 {
		if i == 700 {
			reader.stop()
			onWorkers.Store(0)
		}
		r, err := reader.read()
		if err != nil {
			t.Fatal(err)
		}
		if wantLine := strconv.Itoa(i) + ":" + strconv.Itoa(i+6); r.line != wantLine || i < 3000 && r.line != want[i] {
			t.Fatalf("row %d = %q, want %q", i, r.line, wantLine)
		}
	}
	if got := onWorkers.Load(); got != 0 {
		t.Fatalf("a stopped reader drew %d rows on workers", got)
	}
}

func TestARowReaderCountsOnPastTheLastRowOfARunThatFillsItsBatches(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))
	rows, draw, _ := countingRows(1+2*rowBatch, func(int) bool { return false })
	reader := rows.reader(draw)
	for i := range 1 + 2*rowBatch + 5 {
		r, err := reader.read()
		if err != nil {
			t.Fatal(err)
		}
		if want := strconv.Itoa(i) + ":" + strconv.Itoa(i+6); r.line != want {
			t.Fatalf("row %d = %q, want %q", i, r.line, want)
		}
	}
}

// unevenRows is a run of 3000 rows on a state that already counted to 5. Each row prints its
// number and the next {seq()}, but row 10 counts twice and row 20 not at all, so the rows of
// the first batch count 256 times in all, as 256 rows that each count once do.
func unevenRows() (rowRun, func(*drawstate.State, int) (row, error)) {
	rows := rowRun{state: drawstate.New(1, time.Time{}), seed: 9, count: 3000}
	for range 5 {
		rows.state.Seq("")
	}
	return rows, func(s *drawstate.State, i int) (row, error) {
		line := strconv.Itoa(i)
		if i != 20 {
			line += ":" + strconv.FormatUint(s.Seq(""), 10)
		}
		if i == 10 {
			s.Seq("")
		}
		return row{line: line}, nil
	}
}

func TestARowReaderStoppedInsideABatchOfRowsThatCountApartCountsAsOneCPUDoes(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))
	rows, draw := unevenRows()
	reader := rows.reader(draw)
	for i := range 16 {
		if i == 15 {
			reader.stop()
		}
		r, err := reader.read()
		if err != nil {
			t.Fatal(err)
		}
		if i == 15 && r.line != "15:22" {
			t.Fatalf("row 15 = %q, want 15:22", r.line)
		}
	}
}

func TestAWriteThatFailsInsideABatchOfRowsThatCountApartLeavesTheCountOneCPUDoes(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))
	rows, draw := unevenRows()
	failed := errors.New("full")
	if err := rows.write(draw, func(r row) error {
		if r.line == "15:22" {
			return failed
		}
		return nil
	}); err != failed {
		t.Fatalf("write = %v, want %v", err, failed)
	}
	if got := rows.state.Seq(""); got != 23 {
		t.Fatalf("the next count after a write that failed at row 15 = %d, want 23", got)
	}
}

func TestARowReaderStoppedBeforeItsFirstRowDrawsOnNoWorker(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))
	rows, draw, onWorkers := countingRows(3000, func(int) bool { return false })
	reader := rows.reader(draw)
	reader.stop()
	for i := range 3000 {
		r, err := reader.read()
		if err != nil {
			t.Fatal(err)
		}
		if want := strconv.Itoa(i) + ":" + strconv.Itoa(i+6); r.line != want {
			t.Fatalf("row %d = %q, want %q", i, r.line, want)
		}
	}
	if got := onWorkers.Load(); got != 0 {
		t.Fatalf("a reader stopped before its first row drew %d rows on workers", got)
	}
}
