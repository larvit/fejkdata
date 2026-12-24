package pool

// sequence counts parts that print side by side, in the order a render prints them, so each part is
// weighed against the names the parts before it read.
type sequence struct {
	next poolCount // how the next part is counted
	all  Pool      // the parts added
}

// sequence starts with first, a count p made.
func (p poolCount) sequence(first Pool) sequence {
	first.reads = nameReads(nil).and(first.reads)
	return sequence{next: p.after(first.reads), all: first}
}

func (s *sequence) add(part Pool) {
	reads := s.all.reads.and(part.reads)
	s.all = s.all.times(part)
	s.all.reads = reads
	s.next = s.next.after(part.reads)
}
