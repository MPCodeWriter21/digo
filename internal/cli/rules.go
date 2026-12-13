package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/MPCodeWriter21/digo-tui/internal/analyzer"
	"github.com/MPCodeWriter21/digo-tui/internal/config"
	"github.com/MPCodeWriter21/digo-tui/internal/units"
)

// duplicateFlags are the duplicate-finder options shared by dupes and
// overview.
type duplicateFlags struct {
	Strategy       string
	Scope          string
	MinSize        int64
	SampleBytes    int64
	FuzzyThreshold float64
	MediaFuzzy     bool
	CrossExtension bool
	MediaTokens    []string
	Rules          []string
	RulesFile      string
}

func (d *duplicateFlags) bind(flags *pflag.FlagSet) {
	flags.StringVar(&d.Strategy, "strategy", "", "duplicate strategy: size-samples, full-hash, full-bytes, name, media-name, media-name-fuzzy")
	flags.StringVar(&d.Scope, "scope", "", "compare files, directories, or both")
	flags.Var(newSizeValue(&d.MinSize), "min-size", "ignore candidates smaller than this size")
	flags.Var(newSizeValue(&d.SampleBytes), "sample-bytes", "bytes hashed at each end for size-samples")
	flags.Float64Var(&d.FuzzyThreshold, "fuzzy-threshold", 0, "minimum media-title similarity, 0 to 1")
	flags.BoolVar(&d.MediaFuzzy, "media-fuzzy", false, "group similar media titles")
	flags.BoolVar(&d.CrossExtension, "cross-extension", false, "match media titles across container extensions")
	flags.StringSliceVar(&d.MediaTokens, "media-token", nil, "extra media release tag; repeat or comma separate")
	flags.StringArrayVar(&d.Rules, "rule", nil, "duplicate rule; comma means AND, repeated flags mean OR")
	flags.StringVar(&d.RulesFile, "rules-file", "", "TOML or JSON file holding duplicate rule groups")
}

// tempFlags configure a temp-file scan.
type tempFlags struct {
	Patterns  []string
	NoBuiltin bool
}

func (t *tempFlags) bind(flags *pflag.FlagSet) {
	flags.StringArrayVar(&t.Patterns, "pattern", nil, "extra temp pattern; repeat for more")
	flags.BoolVar(&t.NoBuiltin, "no-builtin-patterns", false, "skip the built-in temp patterns")
}

// parseRuleFlags converts repeated --rule values into analyzer rules. A comma
// separates clauses that must all match; each --rule value is one alternative.
func parseRuleFlags(values []string) (analyzer.DuplicateRules, error) {
	if len(values) == 0 {
		return analyzer.DuplicateRules{}, nil
	}
	rules := analyzer.DuplicateRules{Groups: make([]analyzer.DuplicateRuleGroup, 0, len(values))}
	for index, value := range values {
		clauses, err := parseRuleClauseList(value)
		if err != nil {
			return analyzer.DuplicateRules{}, usagef("--rule %d: %v", index+1, err)
		}
		rules.Groups = append(rules.Groups, analyzer.DuplicateRuleGroup{Clauses: clauses})
	}
	if err := rules.Validate(); err != nil {
		return analyzer.DuplicateRules{}, usagef("invalid --rule: %v", err)
	}
	return rules, nil
}

func parseRuleClauseList(value string) ([]analyzer.DuplicateClause, error) {
	parts := strings.Split(value, ",")
	clauses := make([]analyzer.DuplicateClause, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		clause, err := parseRuleClause(part)
		if err != nil {
			return nil, err
		}
		clauses = append(clauses, clause)
	}
	if len(clauses) == 0 {
		return nil, fmt.Errorf("a rule needs at least one clause")
	}
	return clauses, nil
}

func parseRuleClause(value string) (analyzer.DuplicateClause, error) {
	name, parameter, hasParameter := strings.Cut(value, "@")
	kind, err := analyzer.ParseClauseType(name)
	if err != nil {
		return analyzer.DuplicateClause{}, err
	}
	clause := analyzer.DuplicateClause{Type: kind}
	if !hasParameter {
		return clause, nil
	}
	parameter = strings.TrimSpace(parameter)
	if parameter == "" {
		return analyzer.DuplicateClause{}, fmt.Errorf("clause %q needs a parameter after @", name)
	}
	switch kind {
	case analyzer.ClauseSizeSamples:
		size, err := units.ParseSize(parameter)
		if err != nil {
			return analyzer.DuplicateClause{}, fmt.Errorf("clause %q: %v", name, err)
		}
		clause.SampleSize = size
	case analyzer.ClauseMediaNameFuzzy:
		threshold, err := strconv.ParseFloat(parameter, 64)
		if err != nil || threshold <= 0 || threshold > 1 {
			return analyzer.DuplicateClause{}, fmt.Errorf("clause %q needs a threshold between 0 and 1", name)
		}
		clause.FuzzyThreshold = threshold
	default:
		return analyzer.DuplicateClause{}, fmt.Errorf("clause %q does not take a parameter", name)
	}
	return clause, nil
}

// loadRulesFile reads rule groups from a TOML or JSON file. It accepts the
// config shape ([[duplicates.rules]] / [[rules]]) and a bare JSON array.
func loadRulesFile(path string) (analyzer.DuplicateRules, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return analyzer.DuplicateRules{}, usagef("read --rules-file: %v", err)
	}
	document := struct {
		Rules      []config.RuleGroup `toml:"rules" json:"rules"`
		Duplicates struct {
			Rules []config.RuleGroup `toml:"rules" json:"rules"`
		} `toml:"duplicates" json:"duplicates"`
	}{}
	trimmed := strings.TrimSpace(string(data))
	jsonMode := strings.HasPrefix(trimmed, "{") ||
		(strings.HasPrefix(trimmed, "[") && !strings.HasPrefix(trimmed, "[["))
	if jsonMode {
		if err := json.Unmarshal(data, &document); err != nil {
			var groups []config.RuleGroup
			if arrayErr := json.Unmarshal(data, &groups); arrayErr != nil {
				return analyzer.DuplicateRules{}, usagef("decode --rules-file: %v", err)
			}
			return convertRuleGroups(groups)
		}
	} else if err := toml.Unmarshal(data, &document); err != nil {
		return analyzer.DuplicateRules{}, usagef("decode --rules-file: %v", err)
	}
	groups := document.Rules
	if len(groups) == 0 {
		groups = document.Duplicates.Rules
	}
	if len(groups) == 0 {
		return analyzer.DuplicateRules{}, usagef("--rules-file %s holds no rule groups", path)
	}
	return convertRuleGroups(groups)
}

func convertRuleGroups(groups []config.RuleGroup) (analyzer.DuplicateRules, error) {
	rules := analyzer.DuplicateRules{Groups: make([]analyzer.DuplicateRuleGroup, 0, len(groups))}
	for _, group := range groups {
		converted := analyzer.DuplicateRuleGroup{Clauses: make([]analyzer.DuplicateClause, 0, len(group.Clauses))}
		for _, clause := range group.Clauses {
			kind, err := analyzer.ParseClauseType(clause.Type)
			if err != nil {
				return analyzer.DuplicateRules{}, usagef("%v", err)
			}
			converted.Clauses = append(converted.Clauses, analyzer.DuplicateClause{
				Type:           kind,
				SampleSize:     clause.SampleBytes,
				FuzzyThreshold: clause.FuzzyThreshold,
			})
		}
		rules.Groups = append(rules.Groups, converted)
	}
	if err := rules.Validate(); err != nil {
		return analyzer.DuplicateRules{}, usagef("invalid rules: %v", err)
	}
	return rules, nil
}

// duplicateOptions resolves the duplicate scan options from config and the
// explicit flags, returning the options, the effective rules, and a label for
// summaries.
func (a *App) duplicateOptions(cmd *cobra.Command, rt Runtime, flags *duplicateFlags) (analyzer.DuplicateOptions, analyzer.DuplicateRules, string, error) {
	cfg := rt.Config.Duplicates

	strategyValue := string(cfg.Strategy)
	if changed(cmd, "strategy") {
		strategyValue = flags.Strategy
	}
	strategy, err := analyzer.ParseDuplicateStrategy(strategyValue)
	if err != nil {
		return analyzer.DuplicateOptions{}, analyzer.DuplicateRules{}, "", usagef("%v", err)
	}

	mediaFuzzy := cfg.MediaFuzzy
	if changed(cmd, "media-fuzzy") {
		mediaFuzzy = flags.MediaFuzzy
	}
	if strategy == analyzer.DuplicateByMediaName && mediaFuzzy {
		strategy = analyzer.DuplicateByMediaNameFuzzy
	}

	scopeValue := cfg.Scope
	if scopeValue == "" {
		scopeValue = string(analyzer.DuplicateScopeFiles)
	}
	if changed(cmd, "scope") {
		scopeValue = flags.Scope
	}
	scope, err := analyzer.ParseDuplicateScope(scopeValue)
	if err != nil {
		return analyzer.DuplicateOptions{}, analyzer.DuplicateRules{}, "", usagef("%v", err)
	}

	sampleSize := cfg.SampleBytes
	if changed(cmd, "sample-bytes") {
		sampleSize = flags.SampleBytes
	}
	minSize := cfg.MinSize
	if changed(cmd, "min-size") {
		minSize = flags.MinSize
	}
	fuzzyThreshold := cfg.FuzzyThreshold
	if changed(cmd, "fuzzy-threshold") {
		fuzzyThreshold = flags.FuzzyThreshold
	}
	if fuzzyThreshold < 0 || fuzzyThreshold > 1 {
		return analyzer.DuplicateOptions{}, analyzer.DuplicateRules{}, "", usagef("--fuzzy-threshold must be between 0 and 1")
	}
	crossExtension := cfg.CrossExtension
	if changed(cmd, "cross-extension") {
		crossExtension = flags.CrossExtension
	}
	mediaTokens := cfg.MediaTokens
	if changed(cmd, "media-token") {
		mediaTokens = flags.MediaTokens
	}

	explicitRules := flags.RulesFile != "" || len(flags.Rules) > 0
	if flags.RulesFile != "" && len(flags.Rules) > 0 {
		return analyzer.DuplicateOptions{}, analyzer.DuplicateRules{}, "", usagef("--rule and --rules-file cannot be combined")
	}
	if explicitRules && changed(cmd, "strategy") {
		return analyzer.DuplicateOptions{}, analyzer.DuplicateRules{}, "", usagef("--strategy and --rule cannot be combined")
	}

	var rules analyzer.DuplicateRules
	label := string(strategy)
	if flags.RulesFile != "" {
		rules, err = loadRulesFile(flags.RulesFile)
	} else if len(flags.Rules) > 0 {
		rules, err = parseRuleFlags(flags.Rules)
	} else {
		rules = analyzer.LegacyDuplicateRules(strategy, sampleSize, fuzzyThreshold)
	}
	if err != nil {
		return analyzer.DuplicateOptions{}, analyzer.DuplicateRules{}, "", err
	}
	if explicitRules {
		label = rules.String()
	}

	options := analyzer.DuplicateOptions{
		Root:                      rt.Root,
		Strategy:                  strategy,
		Rules:                     rules,
		SampleSize:                sampleSize,
		Scope:                     scope,
		MinSize:                   minSize,
		MaxDepth:                  rt.MaxDepth,
		Workers:                   rt.Workers,
		Filters:                   rt.Filters,
		FuzzyThreshold:            fuzzyThreshold,
		MediaTokens:               mediaTokens,
		MediaRequireSameExtension: !crossExtension,
	}
	return options, rules, label, nil
}

// tempOptions resolves the temp-file scan options from config and flags.
func (a *App) tempOptions(cmd *cobra.Command, rt Runtime, flags *tempFlags) analyzer.TempOptions {
	builtin := rt.Config.Temp.UseBuiltinPatterns
	if flags != nil && flags.NoBuiltin {
		builtin = false
	}
	patterns := rt.Config.Temp.Patterns
	if flags != nil && changed(cmd, "pattern") {
		patterns = flags.Patterns
	}
	return analyzer.TempOptions{
		Root:               rt.Root,
		MaxDepth:           rt.MaxDepth,
		Workers:            rt.Workers,
		MinFileSize:        rt.MinFileSize,
		MaxFileSize:        rt.MaxFileSize,
		ModifiedAfter:      rt.ModifiedAfter,
		ModifiedBefore:     rt.ModifiedBefore,
		FollowSymlinks:     rt.FollowSymlinks,
		Filters:            rt.Filters,
		UseBuiltinPatterns: builtin,
		Patterns:           patterns,
	}
}
