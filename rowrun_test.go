package fejkdata

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/drawstate"
)

func TestWriteDrawsOnWorkersOnlyARunOfMoreThanOneBatch(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))
	for count, want := range map[int]int64{1: 0, rowBatch: 0, rowBatch + 1: rowBatch + 1} {
		rows := rowRun{state: drawstate.New(1, time.Time{}), count: count}
		var onWorkers atomic.Int64
		written := 0
		err := rows.write(func(s *drawstate.State) (row, error) {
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
