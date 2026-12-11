package fejkdata

import (
	"runtime"
	"sync"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// rowRun is the rows one Write writes. Row i draws from seed and i alone, as SeedRow seeds it, so
// the rows are the same drawn in order from state or on every CPU from states of their own.
type rowRun struct {
	state *drawstate.State // the generator's, which holds the {seq()} counters
	seed  uint64
	count int
}

// row is one drawn row: the line to write, and under a record format the record it is of.
type row struct {
	line   string
	record *Record
}

// rowBatch is the rows a worker draws at a time: enough that handing them over costs little
// beside drawing them, and few enough that a run of some thousand rows still uses every CPU.
const rowBatch = 256

// write draws each row with draw and hands it to put, in row order and on the calling goroutine.
// A run of more than one batch draws on every CPU that runtime.GOMAXPROCS gives.
//
// A row that calls {seq()} or tick must be drawn in row order, and only drawing a row tells
// whether it does: a choice may reach the call in one row of a thousand. So the workers' rows
// are written up to the first batch that counted, and every row from that batch on is drawn in
// order from rows.state, which counts on the generator's counters. Each row draws from its own
// seed, so those rows are what the workers would have drawn, with the right count.
func (rows rowRun) write(draw func(*drawstate.State) (row, error), put func(row) error) error {
	first := 0
	if workers := min(runtime.GOMAXPROCS(0), (rows.count+rowBatch-1)/rowBatch); workers > 1 {
		var err error
		if first, err = rows.writeUncounted(workers, draw, put); err != nil {
			return err
		}
	}
	for i := first; i < rows.count; i++ {
		rows.state.SeedRow(rows.seed, i)
		r, err := draw(rows.state)
		if err != nil {
			return err
		}
		if err := put(r); err != nil {
			return err
		}
	}
	return nil
}

// drawnBatch is the rows a worker drew of one batch.
type drawnBatch struct {
	rows    []row
	err     error // what drawing the row after rows returned
	counted bool  // whether the worker's state has counted, so the rows are to discard
}

// batchJob is a batch to draw, and where its worker leaves it.
type batchJob struct {
	first, count int
	drawn        chan drawnBatch
}

// writeUncounted draws the batches on workers goroutines and puts their rows in row order. It
// returns the row to go on from in row order: the first of the first batch that counted, or
// rows.count where none did. No worker still draws when it returns.
func (rows rowRun) writeUncounted(workers int, draw func(*drawstate.State) (row, error), put func(row) error) (int, error) {
	jobs, ordered, stop := make(chan batchJob), make(chan batchJob, 2*workers), make(chan struct{})
	var drawing sync.WaitGroup
	defer drawing.Wait()
	defer close(stop)
	drawing.Add(workers + 1)
	for range workers {
		go func() {
			defer drawing.Done()
			s := rows.state.Worker()
			for j := range jobs {
				j.drawn <- rows.drawBatch(s, j, draw)
			}
		}()
	}
	go func() {
		defer drawing.Done()
		rows.handOut(jobs, ordered, stop)
	}()
	for j := range ordered {
		b := <-j.drawn
		if b.counted {
			return j.first, nil
		}
		if err := putBatch(b, put); err != nil {
			return 0, err
		}
	}
	return rows.count, nil
}

// handOut sends each batch of rows to ordered, where the writer takes them in row order, and to
// jobs, where a worker takes it. ordered holds two batches per worker, so the workers draw at
// most that far ahead of the writer. It stops handing out when stop closes.
func (rows rowRun) handOut(jobs, ordered chan<- batchJob, stop <-chan struct{}) {
	defer close(jobs)
	defer close(ordered)
	for first := 0; first < rows.count; first += rowBatch {
		j := batchJob{first: first, count: min(rowBatch, rows.count-first), drawn: make(chan drawnBatch, 1)}
		select {
		case ordered <- j:
		case <-stop:
			return
		}
		select {
		case jobs <- j:
		case <-stop:
			return
		}
	}
}

func (rows rowRun) drawBatch(s *drawstate.State, j batchJob, draw func(*drawstate.State) (row, error)) drawnBatch {
	b := drawnBatch{rows: make([]row, 0, j.count)}
	for i := j.first; i < j.first+j.count && b.err == nil; i++ {
		s.SeedRow(rows.seed, i)
		var r row
		if r, b.err = draw(s); b.err == nil {
			b.rows = append(b.rows, r)
		}
	}
	b.counted = s.Counted()
	return b
}

// putBatch puts b's rows, then returns the error that ended its drawing, if any.
func putBatch(b drawnBatch, put func(row) error) error {
	for _, r := range b.rows {
		if err := put(r); err != nil {
			return err
		}
	}
	return b.err
}
