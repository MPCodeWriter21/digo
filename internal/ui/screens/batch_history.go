package screens

import "github.com/MPCodeWriter21/digo-tui/internal/batch"

// batchOpKind names the operation an undo or redo touched.
type batchOpKind int

const (
	batchOpNone batchOpKind = iota
	batchOpRename
	batchOpMove
)

// batchRedo stacks the undone batches newest last. A new apply clears it, so
// redo is available only while nothing newer has run.
type batchRedo struct {
	renames []batch.Result
	moves   []batch.MoveResult
}

// clear drops every redo entry.
func (r *batchRedo) clear() {
	r.renames = nil
	r.moves = nil
}

// available reports whether a redo can still run.
func (r *batchRedo) available() bool {
	return len(r.renames) > 0 || len(r.moves) > 0
}

// pushRename records one undone rename.
func (r *batchRedo) pushRename(result batch.Result) {
	r.renames = append(r.renames, result)
}

// pushMove records one undone move.
func (r *batchRedo) pushMove(result batch.MoveResult) {
	r.moves = append(r.moves, result)
}

// batchOutcome reports what undo or redo did. Performed is false when the
// stack was empty; Err is set when the filesystem rejected part of the run.
type batchOutcome struct {
	Kind      batchOpKind
	Count     int
	Err       error
	Performed bool
}

// undoBatch reverses the newest applied batch and moves it to the redo stack.
func undoBatch(lastRename **batch.Result, lastMove **batch.MoveResult, redo *batchRedo) batchOutcome {
	if *lastMove != nil && len((*lastMove).Done) > 0 {
		result := **lastMove
		if err := result.Undo(); err != nil {
			return batchOutcome{Kind: batchOpMove, Err: err, Performed: true}
		}
		*lastMove = nil
		redo.pushMove(result)
		return batchOutcome{Kind: batchOpMove, Count: len(result.Done), Performed: true}
	}
	if *lastRename == nil || len((*lastRename).Done) == 0 {
		return batchOutcome{}
	}
	result := **lastRename
	if err := result.Undo(); err != nil {
		return batchOutcome{Kind: batchOpRename, Err: err, Performed: true}
	}
	*lastRename = nil
	redo.pushRename(result)
	return batchOutcome{Kind: batchOpRename, Count: len(result.Done), Performed: true}
}

// redoBatch reapplies the newest undone batch. A partial failure keeps the
// finished part as the last batch and pushes the rest back for another try.
func redoBatch(lastRename **batch.Result, lastMove **batch.MoveResult, redo *batchRedo) batchOutcome {
	if count := len(redo.moves); count > 0 {
		op := redo.moves[count-1]
		redo.moves = redo.moves[:count-1]
		result, err := op.Redo()
		if err != nil {
			if len(result.Done) > 0 {
				*lastMove = &result
				*lastRename = nil
				redo.moves = append(redo.moves, batch.MoveResult{Done: op.Done[len(result.Done):]})
			} else {
				redo.moves = append(redo.moves, op)
			}
			return batchOutcome{Kind: batchOpMove, Count: len(result.Done), Err: err, Performed: true}
		}
		*lastMove = &result
		*lastRename = nil
		return batchOutcome{Kind: batchOpMove, Count: len(result.Done), Performed: true}
	}
	if count := len(redo.renames); count > 0 {
		op := redo.renames[count-1]
		redo.renames = redo.renames[:count-1]
		result, err := op.Redo()
		if err != nil {
			if len(result.Done) > 0 {
				*lastRename = &result
				*lastMove = nil
				redo.renames = append(redo.renames, batch.Result{Done: op.Done[len(result.Done):]})
			} else {
				redo.renames = append(redo.renames, op)
			}
			return batchOutcome{Kind: batchOpRename, Count: len(result.Done), Err: err, Performed: true}
		}
		*lastRename = &result
		*lastMove = nil
		return batchOutcome{Kind: batchOpRename, Count: len(result.Done), Performed: true}
	}
	return batchOutcome{}
}

// batchWord is the singular noun for one undone or redone change.
func batchWord(kind batchOpKind) string {
	if kind == batchOpMove {
		return "path"
	}
	return "name"
}

// batchWords is the plural noun for one undone or redone change.
func batchWords(kind batchOpKind) string {
	if kind == batchOpMove {
		return "paths"
	}
	return "names"
}
