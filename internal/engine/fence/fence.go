// Package fence proves a finished node tree at load. It refuses a reference cycle, a repeat past
// the cap, a template that could render a value its datatype, its calc or an id call forbids, and one
// that two readers could read differently.
//
// The proofs share one walk over the tree, so their files are one package, more than the seven a
// level aims at.
package fence

import (
	"errors"
	"reflect"

	"github.com/larvit/fejkdata/internal/engine/fence/names"
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/pool"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/mistakes"
)

// NodeSet is the set of nodes one fence covers, walked by calling it with fn.
type NodeSet = func(fn func(at mistakes.Place, n tree.Node) error) error

// GoStruct is the Go struct a record was loaded for. Each field of Type sets the datatype of
// its column of Record, which a datatype option sets in a record loaded from data. Place names
// the struct in an error.
type GoStruct struct {
	Place  mistakes.Place
	Type   reflect.Type
	Record *tree.Template
}

// Check runs every fence over a finished load: nodes and their templates ts. Columns are typed
// by the data, or by typedBy where it is set.
// names.RefuseReadsInsideFields comes before the cycle check: a name read inside the field bound
// to it is also a reference cycle, and its error says how to fix the read. The cycle check comes
// before Templates and checkNodes, whose walks recurse unguarded. A struct's fields are checked
// last, once checkNodes has refused what no column may hold.
func Check(nodes NodeSet, ts []load.TemplateSite, typedBy *GoStruct) error {
	if err := names.RefuseReadsInsideFields(ts); err != nil {
		return err
	}
	if err := checkNoCycles(nodes); err != nil {
		return err
	}
	if err := Templates(ts); err != nil {
		return err
	}
	if typedBy == nil {
		if err := checkColumns(nodes); err != nil {
			return err
		}
		return checkNodes(nodes)
	}
	if err := checkNodes(nodes); err != nil {
		return err
	}
	return typedBy.checkFields()
}

// Templates runs the template fences over the finished templates of ts.
func Templates(ts []load.TemplateSite) error {
	for _, fence := range []func([]load.TemplateSite) error{
		proveCallOperands, proveDrawLengths, refuseSelfReads, refuseFilteredTails, names.RefuseReads,
	} {
		if err := fence(ts); err != nil {
			return err
		}
	}
	return nil
}

func proveCallOperands(ts []load.TemplateSite) error {
	proof := &valueProof{}
	for _, s := range ts {
		if err := proof.checkCalcs(s.Place, s.Template); err != nil {
			return err
		}
		if err := proveAddDays(s.Place, s.Template); err != nil {
			return err
		}
		if err := proof.proveIDCalls(s.Place, s.Template); err != nil {
			return err
		}
	}
	return nil
}

// checkNodes runs the per-node fences over s, each over every node before the next,
// so which of several broken nodes is reported does not depend on the walk. The last fence
// reports every unique column it refuses.
func checkNodes(s NodeSet) error {
	mem := RenderCounts{}
	if err := s(func(at mistakes.Place, n tree.Node) error { return RepeatCheck(at, n, mem) }); err != nil {
		return err
	}
	if err := s((&valueProof{}).checkDatatype); err != nil {
		return err
	}
	if err := checkBoundColumns(s); err != nil {
		return err
	}
	counter := pool.NewCounter()
	var refused []error
	_ = s(func(at mistakes.Place, n tree.Node) error {
		refused = append(refused, checkUnique(at, n, counter))
		return nil
	})
	return errors.Join(refused...)
}
