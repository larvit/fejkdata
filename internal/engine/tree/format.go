package tree

// UnboundRead is a token reading a head no field holds, which only a name bound around the
// template can answer; refusal is the error where none does, and body is the token's.
type UnboundRead struct {
	head, body string
	refusal    error
}

func NewUnboundRead(head, body string, refusal error) UnboundRead {
	return UnboundRead{head, body, refusal}
}

func (u UnboundRead) Body() string { return u.body }

func (u UnboundRead) Refusal() error { return u.refusal }

func (u UnboundRead) Head() string { return u.head }

// FormatOps is a compiled format: its ops.
type FormatOps struct {
	ops []Op
}

func NewFormatOps(ops []Op) FormatOps { return FormatOps{ops} }

func (f FormatOps) Ops() []Op { return f.ops }
