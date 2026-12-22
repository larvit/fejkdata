package fejkdata

import (
	"runtime"
	"sync"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/invariant"
)

// rowRun is the rows one Write writes, or the records of one template of a run. Row i draws from seed and i alone, as SeedRow seeds it, so
// the rows are the same drawn in order from state or on every CPU from states of their own.
type rowRun struct {
	state *drawstate.State // draws the rows drawn in order, and holds the run's {seq()} counters
	seed  uint64
	count int
	// unique keeps the rows' unique columns apart, nil where the rows have none.
	unique *uniqueRows
}

// row is one drawn row: the line to write, and under a record format the record it is of.
type row struct {
	line   string
	record *Record
	unique []uint64 // the hash of the row's value in each redrawn unique column
}

// drawRow draws row i of a run from s, which is seeded for that row.
type drawRow func(s *drawstate.State, i int) (row, error)

// rowBatch is the rows a worker draws at a time: enough that handing them over costs little
// beside drawing them, and few enough that a run of some thousand rows still uses every CPU.
const rowBatch = 256

// write draws each row with draw and hands it to put, in row order and on the calling goroutine.
func (rows rowRun) write(draw drawRow, put func(row) error) error {
	r := rows.reader(draw)
	defer r.stop()
	for range rows.count {
		drawn, err := r.read()
		if err != nil {
			return err
		}
		if err := put(drawn); err != nil {
			return err
		}
	}
	return nil
}

// rowReader reads a run's rows in row order, one per read. It draws the first row from
// rows.state. Where more than one batch follows, it then draws the rows after it on a goroutine
// per batch, up to runtime.GOMAXPROCS of them, until stop, the run's last row, or a batch to
// draw again. From there it draws each row from rows.state, past the run's last row too.
//
// A row that calls {seq()} or tick reads a counter, which holds what the rows before it left.
// A worker can't know that, so it counts by drawstate.Steps, which states the model. A batch
// whose every row kept to it holds the rows that drawing in order gives, so a reader may stop
// inside it. A batch with a row that didn't, as where a choice reaches a {seq()} in one row of a
// thousand, is drawn again in order, with every row after it. So is a batch with a row that
// failed, which then fails in its place.
type rowReader struct {
	rows    rowRun
	draw    drawRow
	next    int        // the row the next read returns
	ahead   *rowsAhead // the workers drawing ahead of next, or nil where rows.state draws
	batch   []row      // rows a worker drew that are still to read, from row next
	stopped bool       // stop was called, so no read starts workers
	// before is the counters before the last row drawn in order, kept where rows.unique may
	// have that row drawn again.
	before map[string]uint64
}

func (rows rowRun) reader(draw drawRow) *rowReader { return &rowReader{rows: rows, draw: draw} }

// read returns the next row, drawn again where a unique column of it printed an earlier row's value.
func (r *rowReader) read() (row, error) {
	drawn, err := r.readDrawn()
	if err != nil {
		return drawn, err
	}
	if c := r.rows.unique.admit(drawn.unique); c != nil {
		return r.redraw(r.next-1, c)
	}
	return drawn, nil
}

// redraw draws row i again from rows.state, seeded for each attempt, until rows.unique admits
// it. Each attempt starts from the counters before the row. The workers drew the later rows by
// r.ahead.steps. Where the redrawn row broke that model, the later rows are dropped, and drawn in
// order from the counters it left. Where no attempt is admitted, the workers end there too, so
// rows.state keeps the counters the last attempt left, as drawing in order does.
func (r *rowReader) redraw(i int, c *redrawnColumn) (row, error) {
	state := r.rows.state
	if r.ahead != nil {
		state.CountFrom(r.ahead.steps, i)
		r.before = state.Counts()
	}
	for attempt := 1; c != nil && attempt <= redraws; attempt++ {
		state.Restore(r.before)
		state.SeedRedraw(r.rows.seed, i, attempt)
		drawn, err := r.draw(state, i)
		if err != nil {
			return drawn, err
		}
		if c = r.rows.unique.admit(drawn.unique); c == nil {
			r.keepAhead(i)
			return drawn, nil
		}
	}
	if r.ahead != nil {
		r.endAhead()
	}
	return row{}, r.rows.unique.spent(c, i)
}

// keepAhead ends the workers where rows.state, after row i, doesn't count as their rows do.
func (r *rowReader) keepAhead(i int) {
	if r.ahead != nil && !r.rows.state.CountsAt(r.ahead.steps, i+1) {
		r.endAhead()
	}
}

func (r *rowReader) readDrawn() (row, error) {
	if r.next == 0 {
		return r.readFirst()
	}
	if len(r.batch) == 0 && r.ahead != nil {
		if r.batch = r.ahead.batch(); r.batch == nil {
			r.stop()
		}
	}
	if len(r.batch) == 0 {
		return r.readInOrder()
	}
	drawn := r.batch[0]
	r.batch = r.batch[1:]
	r.next++
	return drawn, nil
}

func (r *rowReader) readFirst() (row, error) {
	before := r.rows.state.Counts()
	drawn, err := r.readInOrder()
	workers := min(runtime.GOMAXPROCS(0), (r.rows.count-1+rowBatch-1)/rowBatch)
	if err == nil && workers > 1 && !r.stopped {
		r.ahead = r.rows.drawAhead(workers, r.draw, r.rows.state.StepsSince(before))
	}
	return drawn, err
}

func (r *rowReader) readInOrder() (row, error) {
	if r.rows.unique != nil {
		r.before = r.rows.state.Counts()
	}
	r.rows.state.SeedRow(r.rows.seed, r.next)
	r.next++
	return r.draw(r.rows.state, r.next-1)
}

// stop ends the workers, and sets rows.state to count on from the last row read. No worker
// draws once it returns, and every later read draws in order.
func (r *rowReader) stop() {
	r.stopped = true
	if r.ahead == nil {
		return
	}
	steps := r.ahead.steps
	r.endAhead()
	r.rows.state.CountFrom(steps, r.next)
}

// endAhead ends the workers and drops the rows they drew, leaving rows.state's counters as they are.
func (r *rowReader) endAhead() {
	close(r.ahead.stop)
	r.ahead.drawing.Wait()
	r.ahead, r.batch = nil, nil
}

// rowsAhead is the workers drawing a run's rows from row 1 on, and the batches they drew.
type rowsAhead struct {
	steps   drawstate.Steps
	ordered chan batchJob // the batches in row order
	stop    chan struct{}
	drawing sync.WaitGroup
}

// batchJob is a batch to draw, and where its worker leaves it: its rows, or nil for a batch to
// draw again in order.
type batchJob struct {
	first, count int
	drawn        chan []row
}

func (rows rowRun) drawAhead(workers int, draw drawRow, steps drawstate.Steps) *rowsAhead {
	a := &rowsAhead{steps: steps, ordered: make(chan batchJob, 2*workers), stop: make(chan struct{})}
	jobs := make(chan batchJob)
	a.drawing.Add(workers + 1)
	for range workers {
		go func() {
			defer a.drawing.Done()
			s := rows.state.Worker()
			for j := range jobs {
				j.drawn <- rows.drawBatch(s, j, draw, steps)
			}
		}()
	}
	go func() {
		defer a.drawing.Done()
		rows.handOut(jobs, a.ordered, a.stop)
	}()
	return a
}

// batch is the next batch in row order, or nil where none is left or it is one to draw again.
func (a *rowsAhead) batch() []row {
	j, more := <-a.ordered
	if !more {
		return nil
	}
	return <-j.drawn
}

// handOut sends each batch of rows after the first row to ordered, where the reader takes them in
// row order, and to jobs, where a worker takes it. ordered holds two batches per worker, so the
// workers draw at most that far ahead of the reader.
func (rows rowRun) handOut(jobs, ordered chan<- batchJob, stop <-chan struct{}) {
	defer close(jobs)
	defer close(ordered)
	for first := 1; first < rows.count; first += rowBatch {
		j := batchJob{first: first, count: min(rowBatch, rows.count-first), drawn: make(chan []row, 1)}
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

// drawBatch draws batch j on a worker. A batch that failed, or broke an invariant, comes back nil: the
// reader draws it again in order, on the calling goroutine, where the same failure reaches the call
// that started the run.
func (rows rowRun) drawBatch(s *drawstate.State, j batchJob, draw drawRow, steps drawstate.Steps) []row {
	batch, err := invariant.Return(func() ([]row, error) { return rows.drawRows(s, j, draw, steps), nil })
	if err != nil {
		return nil
	}
	return batch
}

func (rows rowRun) drawRows(s *drawstate.State, j batchJob, draw drawRow, steps drawstate.Steps) []row {
	batch := make([]row, 0, j.count)
	s.CountFrom(steps, j.first)
	for i := j.first; i < j.first+j.count; i++ {
		s.SeedRow(rows.seed, i)
		r, err := draw(s, i)
		if err != nil || !s.CountsAt(steps, i+1) {
			return nil
		}
		batch = append(batch, r)
	}
	return batch
}
