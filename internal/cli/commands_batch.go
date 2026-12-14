package cli

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/MPCodeWriter21/digo-tui/internal/batch"
	"github.com/MPCodeWriter21/digo-tui/internal/cli/schema"
)

func (a *App) newBatchCommands() []*cobra.Command {
	command := &cobra.Command{
		Use:   "batch",
		Short: "Plan, apply, undo, and redo bulk renames and moves",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	command.AddCommand(
		a.newBatchRenameCommand(),
		a.newBatchMoveCommand(),
		a.newBatchUndoCommand(),
		a.newBatchRedoCommand(),
		a.newBatchListCommand(),
		a.newBatchPruneCommand(),
	)
	return []*cobra.Command{command}
}

// ---------------------------------------------------------------------------
// Plan payload

type batchChangeData struct {
	Old    string `json:"old"`
	New    string `json:"new,omitempty"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
	Rule   string `json:"rule,omitempty"`
}

type batchPlanData struct {
	Command   string            `json:"command"`
	Root      string            `json:"root"`
	Policy    string            `json:"policy"`
	DryRun    bool              `json:"dry_run"`
	Applied   bool              `json:"applied"`
	Changes   []batchChangeData `json:"changes"`
	OK        int               `json:"ok"`
	Unchanged int               `json:"unchanged"`
	Conflict  int               `json:"conflict"`
	Skip      int               `json:"skip"`
	Invalid   int               `json:"invalid"`
	Unmatched int               `json:"unmatched"`
	Overwrite int               `json:"overwrite"`
	UndoID    string            `json:"undo_id,omitempty"`
}

func (d *batchPlanData) count() {
	for _, change := range d.Changes {
		switch batch.ChangeStatus(change.Status) {
		case batch.StatusOK:
			d.OK++
		case batch.StatusUnchanged:
			d.Unchanged++
		case batch.StatusConflict:
			d.Conflict++
		case batch.StatusSkip:
			d.Skip++
		case batch.StatusInvalid:
			d.Invalid++
		case batch.StatusUnmatched:
			d.Unmatched++
		case batch.StatusOverwrite:
			d.Overwrite++
		}
	}
}

func (a *App) printBatchPlan(data batchPlanData) {
	if a.flags.JSON {
		return
	}
	if len(data.Changes) == 0 {
		a.printer.Notice("no changes")
		return
	}
	rows := make([][]string, 0, len(data.Changes))
	for _, change := range data.Changes {
		rows = append(rows, []string{change.Status, change.Old, change.New, change.Reason, change.Rule})
	}
	_ = a.printer.Table([]string{"Status", "Old", "New", "Reason", "Rule"}, rows)
	a.printer.Summary("%d ok, %d unchanged, %d conflict, %d skip, %d invalid, %d unmatched, %d overwrite",
		data.OK, data.Unchanged, data.Conflict, data.Skip, data.Invalid, data.Unmatched, data.Overwrite)
	if data.UndoID != "" {
		a.printer.Summary("Undo with: digo -c batch undo --id %s", data.UndoID)
	} else if !data.DryRun {
		a.printer.Notice("no changes applied; pass --apply to run the plan")
	}
}

func (a *App) finishBatchPlan(command string, data batchPlanData, applyErr error) error {
	issues := make([]schema.Issue, 0)
	if applyErr != nil {
		issues = append(issues, schema.Issue{Op: "apply", Path: data.Root, Message: applyErr.Error()})
	}
	if a.flags.JSON {
		if err := a.printer.Emit(command, data.Root, data, issues); err != nil {
			return err
		}
	} else if applyErr != nil {
		a.printer.Notice("%v", applyErr)
	}
	if applyErr == nil {
		return nil
	}
	code := ExitRuntime
	if data.Applied {
		code = ExitPartial
	}
	return &ExitError{
		Code:     code,
		Err:      applyErr,
		Reported: true,
	}
}

// batchPaths returns the selected paths from arguments or --from / --null.
func (a *App) batchPaths(command string, args []string) ([]string, error) {
	if len(args) > 0 && (a.flags.From != "" || a.flags.Null) {
		return nil, usagef("%s takes path arguments or --from, not both", command)
	}
	if len(args) > 0 {
		return args, nil
	}
	paths, err := a.readInputPaths()
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, usagef("%s needs at least one path", command)
	}
	return paths, nil
}

// batchRoot returns the explicit --root or the deepest directory that contains
// every selected path.
func batchRoot(paths []string, explicit string) (string, error) {
	if strings.TrimSpace(explicit) != "" {
		resolved, err := resolveMutationPath(explicit)
		if err != nil {
			return "", err
		}
		return resolved, nil
	}
	absolute := make([]string, 0, len(paths))
	for _, path := range paths {
		resolved, err := resolveMutationPath(path)
		if err != nil {
			return "", err
		}
		absolute = append(absolute, resolved)
	}
	root := filepath.Dir(absolute[0])
	for _, path := range absolute[1:] {
		root = commonDirectory(root, filepath.Dir(path))
	}
	for _, path := range absolute {
		if !isWithinDirectory(root, path) {
			return "", usagef("paths do not share a common root; pass --root")
		}
	}
	return root, nil
}

func commonDirectory(left, right string) string {
	left = filepath.Clean(left)
	right = filepath.Clean(right)
	for {
		if isWithinDirectory(left, right) {
			return right
		}
		if isWithinDirectory(right, left) {
			return left
		}
		parent := filepath.Dir(left)
		if parent == left {
			return parent
		}
		left = parent
	}
}

func isWithinDirectory(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)))
}

// journalFromRename records every completed rename.
func journalFromRename(id, root string, done []batch.Change, now time.Time) batch.Journal {
	journal := batch.Journal{
		ID:        id,
		Command:   "batch rename",
		CreatedAt: now.UTC().Format(time.RFC3339),
		Root:      root,
		Entries:   make([]batch.JournalEntry, 0, len(done)),
	}
	for _, change := range done {
		journal.Entries = append(journal.Entries, batch.JournalEntry{Old: change.Old, New: change.New})
	}
	return journal
}

func journalFromMove(id, root string, done []batch.MoveChange, now time.Time) batch.Journal {
	journal := batch.Journal{
		ID:        id,
		Command:   "batch move",
		CreatedAt: now.UTC().Format(time.RFC3339),
		Root:      root,
		Entries:   make([]batch.JournalEntry, 0, len(done)),
	}
	for _, change := range done {
		journal.Entries = append(journal.Entries, batch.JournalEntry{Old: change.Old, New: change.New})
	}
	return journal
}

func saveJournal(journal batch.Journal) (string, error) {
	if journal.EntryCount() == 0 {
		return "", nil
	}
	store, err := batch.DefaultStore()
	if err != nil {
		return "", err
	}
	// A new applied batch ends the redo chain.
	if err := store.ClearUndone(); err != nil {
		return "", err
	}
	if err := store.Write(journal); err != nil {
		return "", err
	}
	return journal.ID, nil
}

// ---------------------------------------------------------------------------
// batch rename

func (a *App) newBatchRenameCommand() *cobra.Command {
	var (
		regex          string
		replacement    string
		find           string
		replace        string
		prefix         string
		suffix         string
		number         bool
		numberStart    int
		numberStep     int
		numberPadding  int
		numberPosition string
		policy         string
		root           string
		apply          bool
		dryRun         bool
	)
	command := &cobra.Command{
		Use:   "rename PATH...",
		Short: "Plan or apply a bulk rename",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if changed(cmd, "regex") && strings.TrimSpace(regex) == "" {
				return usagef("--regex needs a non-empty expression")
			}
			if regex != "" && find != "" {
				return usagef("--regex and --find cannot be combined")
			}
			if changed(cmd, "replacement") && regex == "" {
				return usagef("--replacement needs --regex")
			}
			if changed(cmd, "replace") && find == "" {
				return usagef("--replace needs --find")
			}
			if changed(cmd, "find") && find == "" {
				return usagef("--find needs a non-empty value")
			}
			numbering := number || changed(cmd, "number-start") || changed(cmd, "number-step") ||
				changed(cmd, "number-padding") || changed(cmd, "number-position")
			if regex == "" && find == "" && prefix == "" && suffix == "" && !numbering {
				return usagef("batch rename needs a transform: --regex, --find, --prefix, --suffix, or --number")
			}
			policyValue, err := batch.ParsePolicy(policy)
			if err != nil {
				return usagef("%v", err)
			}
			position, err := batch.ParseNumberPosition(numberPosition)
			if err != nil {
				return usagef("%v", err)
			}
			paths, err := a.batchPaths("batch rename", args)
			if err != nil {
				return err
			}
			resolvedRoot, err := batchRoot(paths, root)
			if err != nil {
				return err
			}
			options := batch.RenameOptions{
				Root:        resolvedRoot,
				Regex:       regex,
				Replacement: replacement,
				Find:        find,
				Replace:     replace,
				Prefix:      prefix,
				Suffix:      suffix,
				Numbering: batch.Numbering{
					Enabled:  numbering,
					Start:    numberStart,
					Step:     numberStep,
					Padding:  numberPadding,
					Position: position,
				},
				Policy: policyValue,
			}
			plan, err := batch.PlanRename(paths, options)
			if err != nil {
				return runtimef("%v", err)
			}

			data := batchPlanData{
				Command: "batch rename",
				Root:    plan.Root,
				Policy:  plan.Policy.String(),
				DryRun:  !apply || dryRun,
				Changes: make([]batchChangeData, 0, len(plan.Changes)),
			}
			for _, change := range plan.Changes {
				data.Changes = append(data.Changes, batchChangeData{
					Old: change.Old, New: change.New, Status: string(change.Status), Reason: change.Reason,
				})
			}
			data.count()

			var applyErr error
			if apply && !dryRun {
				now := time.Now()
				result, err := plan.Apply()
				applyErr = err
				data.Applied = len(result.Done) > 0
				data.DryRun = false
				undoID, journalErr := saveJournal(journalFromRename(batch.NewJournalID(now), plan.Root, result.Done, now))
				data.UndoID = undoID
				if journalErr != nil {
					journalErr = fmt.Errorf("write undo journal: %w", journalErr)
					if applyErr == nil {
						applyErr = journalErr
					} else {
						applyErr = errors.Join(applyErr, journalErr)
					}
				}
			}
			a.printBatchPlan(data)
			return a.finishBatchPlan("batch rename", data, applyErr)
		},
	}
	command.Flags().StringVar(&regex, "regex", "", "regular expression applied to each name")
	command.Flags().StringVar(&replacement, "replacement", "", "replacement for --regex, with $1-style groups")
	command.Flags().StringVar(&find, "find", "", "literal text to replace")
	command.Flags().StringVar(&replace, "replace", "", "replacement for --find")
	command.Flags().StringVar(&prefix, "prefix", "", "text added before every name")
	command.Flags().StringVar(&suffix, "suffix", "", "text added before the extension")
	command.Flags().BoolVar(&number, "number", false, "add a sequence number")
	command.Flags().IntVar(&numberStart, "number-start", 0, "first sequence number")
	command.Flags().IntVar(&numberStep, "number-step", 1, "sequence step")
	command.Flags().IntVar(&numberPadding, "number-padding", 0, "zero-pad the number to this width")
	command.Flags().StringVar(&numberPosition, "number-position", "suffix", "number position: prefix or suffix")
	command.Flags().StringVar(&policy, "policy", "abort", "collision policy: abort, skip, or auto-suffix")
	command.Flags().StringVar(&root, "root", "", "directory that contains every selected path")
	command.Flags().BoolVar(&apply, "apply", false, "run the plan")
	command.Flags().BoolVar(&dryRun, "dry-run", false, "print the plan even with --apply")
	return command
}

// ---------------------------------------------------------------------------
// batch move

func parseMoveRules(values []string, kind batch.RuleKind, createDirs bool) ([]batch.MoveRule, error) {
	rules := make([]batch.MoveRule, 0, len(values))
	for index, value := range values {
		pattern, destination, ok := strings.Cut(value, "=")
		pattern = strings.TrimSpace(pattern)
		destination = strings.TrimSpace(destination)
		if !ok || pattern == "" || destination == "" {
			return nil, usagef("--rule %q must look like PATTERN=DESTINATION", value)
		}
		rules = append(rules, batch.MoveRule{
			Name:        fmt.Sprintf("Rule %d", index+1),
			Kind:        kind,
			Pattern:     pattern,
			Destination: destination,
			CreateDirs:  createDirs,
		})
	}
	if len(rules) == 0 {
		return nil, usagef("batch move needs at least one --rule PATTERN=DESTINATION")
	}
	return rules, nil
}

func (a *App) newBatchMoveCommand() *cobra.Command {
	var (
		ruleValues []string
		kindValue  string
		createDirs bool
		policy     string
		root       string
		apply      bool
		dryRun     bool
	)
	command := &cobra.Command{
		Use:   "move PATH...",
		Short: "Plan or apply ordered move rules",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			kind, err := batch.ParseRuleKind(kindValue)
			if err != nil {
				return usagef("%v", err)
			}
			rules, err := parseMoveRules(ruleValues, kind, createDirs)
			if err != nil {
				return err
			}
			policyValue, err := batch.ParseMovePolicy(policy)
			if err != nil {
				return usagef("%v", err)
			}
			paths, err := a.batchPaths("batch move", args)
			if err != nil {
				return err
			}
			resolvedRoot, err := batchRoot(paths, root)
			if err != nil {
				return err
			}
			plan, err := batch.PlanMove(paths, batch.MoveOptions{
				Root:   resolvedRoot,
				Rules:  rules,
				Policy: policyValue,
			}, time.Now())
			if err != nil {
				return runtimef("%v", err)
			}

			data := batchPlanData{
				Command: "batch move",
				Root:    plan.Root,
				Policy:  plan.Policy.String(),
				DryRun:  !apply || dryRun,
				Changes: make([]batchChangeData, 0, len(plan.Changes)),
			}
			for _, change := range plan.Changes {
				data.Changes = append(data.Changes, batchChangeData{
					Old: change.Old, New: change.New, Status: string(change.Status),
					Reason: change.Reason, Rule: change.RuleName,
				})
			}
			data.count()

			var applyErr error
			if apply && !dryRun {
				now := time.Now()
				result, err := plan.Apply(policyValue == batch.MoveOverwrite)
				applyErr = err
				data.Applied = len(result.Done) > 0
				data.DryRun = false
				undoID, journalErr := saveJournal(journalFromMove(batch.NewJournalID(now), plan.Root, result.Done, now))
				data.UndoID = undoID
				if journalErr != nil {
					journalErr = fmt.Errorf("write undo journal: %w", journalErr)
					if applyErr == nil {
						applyErr = journalErr
					} else {
						applyErr = errors.Join(applyErr, journalErr)
					}
				}
			}
			a.printBatchPlan(data)
			return a.finishBatchPlan("batch move", data, applyErr)
		},
	}
	command.Flags().StringArrayVar(&ruleValues, "rule", nil, "ordered rule PATTERN=DESTINATION; repeat to add rules")
	command.Flags().StringVar(&kindValue, "kind", "glob", "rule matching: glob or regex")
	command.Flags().BoolVar(&createDirs, "create-dirs", false, "create missing destination directories")
	command.Flags().StringVar(&policy, "policy", "abort", "collision policy: abort, skip, auto-suffix, or overwrite")
	command.Flags().StringVar(&root, "root", "", "directory that contains every selected path and destination")
	command.Flags().BoolVar(&apply, "apply", false, "run the plan")
	command.Flags().BoolVar(&dryRun, "dry-run", false, "print the plan even with --apply")
	return command
}

// ---------------------------------------------------------------------------
// batch undo

type batchUndoData struct {
	ID      string   `json:"id"`
	Command string   `json:"command"`
	Undone  int      `json:"undone"`
	Errors  []string `json:"errors"`
}

func (a *App) newBatchUndoCommand() *cobra.Command {
	var id string
	command := &cobra.Command{
		Use:   "undo",
		Short: "Undo the newest applied batch, or a specific run",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, err := batch.DefaultStore()
			if err != nil {
				return runtimef("%v", err)
			}
			journal, err := selectJournal(store, id)
			if err != nil {
				return err
			}
			undoErr := undoJournal(journal)
			data := batchUndoData{
				ID: journal.ID, Command: journal.Command, Undone: journal.EntryCount(),
				Errors: make([]string, 0),
			}
			if undoErr != nil {
				data.Undone = 0
				data.Errors = append(data.Errors, undoErr.Error())
			} else {
				// Keep the journal marked so batch redo can apply it again.
				journal.Undone = true
				if err := store.Write(journal); err != nil {
					data.Errors = append(data.Errors, err.Error())
				}
			}

			if !a.flags.JSON {
				if len(data.Errors) == 0 {
					a.printer.Summary("Undid %d changes from %s (%s)", data.Undone, data.ID, data.Command)
					a.printer.Notice("Redo with: digo -c batch redo --id %s", data.ID)
				} else {
					a.printer.Notice("undo %s: %s", data.ID, strings.Join(data.Errors, "; "))
				}
			}
			if a.flags.JSON {
				issues := make([]schema.Issue, 0, len(data.Errors))
				for _, message := range data.Errors {
					issues = append(issues, schema.Issue{Op: "undo", Path: journal.Root, Message: message})
				}
				if err := a.printer.Emit("batch undo", journal.Root, data, issues); err != nil {
					return err
				}
			}
			if len(data.Errors) > 0 {
				return &ExitError{Code: ExitRuntime, Err: errors.New(data.Errors[0]), Reported: true}
			}
			return nil
		},
	}
	command.Flags().StringVar(&id, "id", "", "undo this journal id instead of the newest")
	return command
}

// ---------------------------------------------------------------------------
// batch redo

type batchRedoData struct {
	ID      string   `json:"id"`
	Command string   `json:"command"`
	Redone  int      `json:"redone"`
	Errors  []string `json:"errors"`
}

func (a *App) newBatchRedoCommand() *cobra.Command {
	var id string
	command := &cobra.Command{
		Use:   "redo",
		Short: "Redo the newest undone batch, or a specific run",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, err := batch.DefaultStore()
			if err != nil {
				return runtimef("%v", err)
			}
			journal, err := selectUndoneJournal(store, id)
			if err != nil {
				return err
			}
			remaining, redoErr := redoJournal(journal)
			data := batchRedoData{
				ID: journal.ID, Command: journal.Command,
				Redone: journal.EntryCount() - remaining.EntryCount(),
				Errors: make([]string, 0),
			}
			if redoErr != nil {
				data.Errors = append(data.Errors, redoErr.Error())
				// A partial run keeps the rest for another redo.
				if remaining.EntryCount() > 0 && remaining.EntryCount() < journal.EntryCount() {
					if err := store.Write(remaining); err != nil {
						data.Errors = append(data.Errors, err.Error())
					}
				}
			} else if err := store.Remove(journal.ID); err != nil {
				data.Errors = append(data.Errors, err.Error())
			}

			if !a.flags.JSON {
				if len(data.Errors) == 0 {
					a.printer.Summary("Redid %d changes from %s (%s)", data.Redone, data.ID, data.Command)
				} else {
					a.printer.Notice("redo %s: %s", data.ID, strings.Join(data.Errors, "; "))
				}
			}
			if a.flags.JSON {
				issues := make([]schema.Issue, 0, len(data.Errors))
				for _, message := range data.Errors {
					issues = append(issues, schema.Issue{Op: "redo", Path: journal.Root, Message: message})
				}
				if err := a.printer.Emit("batch redo", journal.Root, data, issues); err != nil {
					return err
				}
			}
			if len(data.Errors) > 0 {
				return &ExitError{Code: ExitRuntime, Err: errors.New(data.Errors[0]), Reported: true}
			}
			return nil
		},
	}
	command.Flags().StringVar(&id, "id", "", "redo this undone journal id instead of the newest")
	return command
}

func selectJournal(store batch.Store, id string) (batch.Journal, error) {
	if strings.TrimSpace(id) != "" {
		journal, err := store.Load(strings.TrimSpace(id))
		if errors.Is(err, batch.ErrJournalNotFound) {
			return batch.Journal{}, runtimef("undo journal %q not found", id)
		}
		if err != nil {
			return batch.Journal{}, runtimef("%v", err)
		}
		if journal.Undone {
			return batch.Journal{}, runtimef("journal %q is already undone; use batch redo", journal.ID)
		}
		return journal, nil
	}
	journals, err := store.List()
	if err != nil {
		return batch.Journal{}, runtimef("%v", err)
	}
	for _, journal := range journals {
		if !journal.Undone {
			return journal, nil
		}
	}
	return batch.Journal{}, runtimef("no undo journals to undo")
}

func selectUndoneJournal(store batch.Store, id string) (batch.Journal, error) {
	if strings.TrimSpace(id) != "" {
		journal, err := store.Load(strings.TrimSpace(id))
		if errors.Is(err, batch.ErrJournalNotFound) {
			return batch.Journal{}, runtimef("undo journal %q not found", id)
		}
		if err != nil {
			return batch.Journal{}, runtimef("%v", err)
		}
		if !journal.Undone {
			return batch.Journal{}, runtimef("journal %q is not undone; use batch undo", journal.ID)
		}
		return journal, nil
	}
	journals, err := store.List()
	if err != nil {
		return batch.Journal{}, runtimef("%v", err)
	}
	for _, journal := range journals {
		if journal.Undone {
			return journal, nil
		}
	}
	return batch.Journal{}, runtimef("no undone journals to redo")
}

// journalChanges splits a journal into the rename and move shapes.
func journalChanges(journal batch.Journal) ([]batch.Change, []batch.MoveChange) {
	entries := make([]batch.Change, 0, len(journal.Entries))
	moves := make([]batch.MoveChange, 0, len(journal.Entries))
	for _, entry := range journal.Entries {
		entries = append(entries, batch.Change{Old: entry.Old, New: entry.New})
		moves = append(moves, batch.MoveChange{Old: entry.Old, New: entry.New})
	}
	return entries, moves
}

func undoJournal(journal batch.Journal) error {
	entries, moves := journalChanges(journal)
	switch journal.Command {
	case "batch rename":
		return batch.Result{Done: entries}.Undo()
	case "batch move":
		return batch.MoveResult{Done: moves}.Undo()
	default:
		return fmt.Errorf("unknown journal command %q", journal.Command)
	}
}

// redoJournal applies the journal again. On a partial run it returns the
// entries that still need a redo, so a retry can finish them.
func redoJournal(journal batch.Journal) (batch.Journal, error) {
	entries, moves := journalChanges(journal)
	remaining := journal
	switch journal.Command {
	case "batch rename":
		result, err := batch.Result{Done: entries}.Redo()
		remaining.Entries = journal.Entries[len(result.Done):]
		return remaining, err
	case "batch move":
		result, err := batch.MoveResult{Done: moves}.Redo()
		remaining.Entries = journal.Entries[len(result.Done):]
		return remaining, err
	default:
		return remaining, fmt.Errorf("unknown journal command %q", journal.Command)
	}
}

// ---------------------------------------------------------------------------
// batch list and prune

type batchJournalData struct {
	ID        string `json:"id"`
	Command   string `json:"command"`
	CreatedAt string `json:"created_at"`
	Root      string `json:"root"`
	Entries   int    `json:"entries"`
	Undone    bool   `json:"undone,omitempty"`
}

type batchListData struct {
	Journals []batchJournalData `json:"journals"`
	Total    int                `json:"total"`
}

func (a *App) newBatchListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List undo journals, newest first",
		Args:  noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			store, err := batch.DefaultStore()
			if err != nil {
				return runtimef("%v", err)
			}
			journals, err := store.List()
			if err != nil {
				return runtimef("%v", err)
			}
			data := batchListData{Journals: make([]batchJournalData, 0, len(journals)), Total: len(journals)}
			for _, journal := range journals {
				data.Journals = append(data.Journals, batchJournalData{
					ID: journal.ID, Command: journal.Command, CreatedAt: journal.CreatedAt,
					Root: journal.Root, Entries: journal.EntryCount(), Undone: journal.Undone,
				})
			}
			if !a.flags.JSON {
				if len(data.Journals) == 0 {
					a.printer.Notice("no undo journals")
				} else {
					rows := make([][]string, 0, len(data.Journals))
					for _, journal := range data.Journals {
						status := "applied"
						if journal.Undone {
							status = "undone"
						}
						rows = append(rows, []string{
							journal.ID, journal.Command, journal.CreatedAt,
							fmt.Sprintf("%d", journal.Entries), status, journal.Root,
						})
					}
					_ = a.printer.Table([]string{"ID", "Command", "Created", "Entries", "Status", "Root"}, rows)
					a.printer.Summary("%d journals", data.Total)
				}
			}
			return a.emitJSON("batch list", "", data)
		},
	}
}

func (a *App) newBatchPruneCommand() *cobra.Command {
	var keep int
	command := &cobra.Command{
		Use:   "prune",
		Short: "Delete all but the newest undo journals",
		Args:  noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if keep < 0 {
				return usagef("--keep must be zero or greater")
			}
			store, err := batch.DefaultStore()
			if err != nil {
				return runtimef("%v", err)
			}
			removed, err := store.Prune(keep)
			if err != nil {
				return runtimef("%v", err)
			}
			data := struct {
				Keep    int      `json:"keep"`
				Removed []string `json:"removed"`
			}{Keep: keep, Removed: removed}
			if !a.flags.JSON {
				a.printer.Summary("Kept %d journals, removed %d", keep, len(removed))
			}
			return a.emitJSON("batch prune", "", data)
		},
	}
	command.Flags().IntVar(&keep, "keep", batch.DefaultJournalKeep, "number of newest journals to keep")
	return command
}
