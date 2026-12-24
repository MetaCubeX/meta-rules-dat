package processor

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/MetaCubeX/meta-rules-dat/internal/config"
	"github.com/MetaCubeX/meta-rules-dat/internal/parser"
)

// Fetcher retrieves remote rule lists and local files for Build.
type Fetcher interface {
	Prefetch(ctx context.Context, urls []string) error
	FetchURL(ctx context.Context, rawURL string) ([]byte, error)
	ReadFile(path string) ([]byte, error)
}

// Site is a compiled, sorted geosite category ready for serialization.
type Site struct {
	Name    string
	Entries []*parser.Entry
}

// BuildResult holds the compiled sites and summary counts for reporting.
type BuildResult struct {
	Sites            []Site
	RuleEntryCounts  map[string]int
	TotalEntryCount  int
}

type builder struct {
	ctx        context.Context
	cfg        *config.Config
	fetcher    Fetcher
	baseDir    *parser.V2FlyDir
	rulesByKey map[string]config.Rule

	resolving map[string]bool
	resolved  map[string]*resolvedRule
}

type resolvedRule struct {
	rough map[string]*parser.Entry
	final []*parser.Entry
}

// Build executes the full config-driven rule pipeline and returns sorted sites.
func Build(ctx context.Context, cfg *config.Config, fetcher Fetcher) (*BuildResult, error) {
	if err := fetcher.Prefetch(ctx, cfg.RemoteURLs()); err != nil {
		return nil, err
	}

	b := &builder{
		ctx:        ctx,
		cfg:        cfg,
		fetcher:    fetcher,
		rulesByKey: make(map[string]config.Rule, len(cfg.Rules)),
		resolving:  make(map[string]bool),
		resolved:   make(map[string]*resolvedRule, len(cfg.Rules)),
	}
	for name, rule := range cfg.Rules {
		b.rulesByKey[strings.ToUpper(name)] = rule
	}

	if cfg.Base != "" {
		baseDir, err := parser.LoadV2FlyDir(cfg.Base)
		if err != nil {
			return nil, err
		}
		b.baseDir = baseDir
	}

	for name := range b.rulesByKey {
		if _, err := b.resolveRule(name); err != nil {
			return nil, fmt.Errorf("build rule %q: %w", strings.ToLower(name), err)
		}
	}

	siteMap := make(map[string][]*parser.Entry)
	if b.baseDir != nil {
		for _, name := range b.baseDir.ListNames() {
			if _, overridden := b.resolved[name]; overridden {
				continue
			}
			rough, _ := b.baseDir.RoughEntries(name)
			if len(rough) == 0 {
				continue
			}
			siteMap[name] = Polish(rough)
		}
	}

	ruleCounts := make(map[string]int, len(b.resolved))
	for name, rr := range b.resolved {
		ruleCounts[strings.ToLower(name)] = len(rr.final)
		if len(rr.final) == 0 {
			continue
		}
		siteMap[name] = rr.final
	}

	sites := make([]Site, 0, len(siteMap))
	totalEntries := 0
	for name, entries := range siteMap {
		sites = append(sites, Site{Name: name, Entries: entries})
		totalEntries += len(entries)
	}
	slices.SortFunc(sites, func(a, b Site) int {
		return strings.Compare(a.Name, b.Name)
	})

	return &BuildResult{
		Sites:           sites,
		RuleEntryCounts: ruleCounts,
		TotalEntryCount: totalEntries,
	}, nil
}

func (b *builder) resolveRule(upperName string) (*resolvedRule, error) {
	if rr, ok := b.resolved[upperName]; ok {
		return rr, nil
	}
	if b.resolving[upperName] {
		return nil, fmt.Errorf("circular rule include involving %q", strings.ToLower(upperName))
	}

	rule, ok := b.rulesByKey[upperName]
	if !ok {
		return nil, fmt.Errorf("rule %q not found", strings.ToLower(upperName))
	}

	b.resolving[upperName] = true
	defer delete(b.resolving, upperName)

	rough := make(map[string]*parser.Entry)

	for _, src := range rule.From {
		entries, err := b.loadSource(src)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if src.AsFull {
				e = e.AsFull()
			}
			rough[e.Plain] = e
		}
	}

	for _, line := range rule.Add {
		e, err := parser.ParseV2FlyLine(line)
		if err != nil {
			return nil, fmt.Errorf("parse add %q: %w", line, err)
		}
		rough[e.Plain] = e
	}

	if err := b.applyExclude(rough, rule.Exclude); err != nil {
		return nil, err
	}

	final := Polish(rough)

	if rule.MinEntries > 0 && len(final) < rule.MinEntries {
		return nil, fmt.Errorf("entry count %d is below min_entries %d", len(final), rule.MinEntries)
	}

	rr := &resolvedRule{rough: rough, final: final}
	b.resolved[upperName] = rr
	return rr, nil
}

func (b *builder) loadSource(src config.Source) ([]*parser.Entry, error) {
	switch {
	case src.Base != "":
		rough, ok := b.baseDir.RoughEntries(src.Base)
		if !ok {
			return nil, fmt.Errorf("base category %q not found in %q", src.Base, b.cfg.Base)
		}
		entries := make([]*parser.Entry, 0, len(rough))
		for _, e := range rough {
			entries = append(entries, e)
		}
		return entries, nil

	case src.Include != "":
		target := strings.ToUpper(src.Include)
		if _, inRules := b.rulesByKey[target]; inRules {
			rr, err := b.resolveRule(target)
			if err != nil {
				return nil, fmt.Errorf("include %q: %w", src.Include, err)
			}
			entries := make([]*parser.Entry, 0, len(rr.rough))
			for _, e := range rr.rough {
				entries = append(entries, e)
			}
			return entries, nil
		}
		if b.baseDir != nil {
			if rough, ok := b.baseDir.RoughEntries(target); ok {
				entries := make([]*parser.Entry, 0, len(rough))
				for _, e := range rough {
					entries = append(entries, e)
				}
				return entries, nil
			}
		}
		return nil, fmt.Errorf("included category %q not found", src.Include)

	case src.File != "":
		if src.Format == "" || src.Format == config.FormatV2Fly {
			return parser.LoadV2FlyFile(src.File)
		}
		data, err := b.fetcher.ReadFile(src.File)
		if err != nil {
			return nil, err
		}
		return parser.ParseByFormat(bytes.NewReader(data), src.Format, src.File)

	case src.URL != "":
		data, err := b.fetcher.FetchURL(b.ctx, src.URL)
		if err != nil {
			return nil, err
		}
		return parser.ParseByFormat(bytes.NewReader(data), src.Format, src.URL)

	default:
		return nil, fmt.Errorf("empty source")
	}
}

func (b *builder) applyExclude(rough map[string]*parser.Entry, ex config.Exclude) error {
	if len(ex.Domains) == 0 && len(ex.Files) == 0 && len(ex.Attrs) == 0 && len(ex.Suffixes) == 0 {
		return nil
	}

	excludedDomains := make(map[string]struct{}, len(ex.Domains))
	for _, d := range ex.Domains {
		excludedDomains[strings.ToLower(strings.TrimSpace(d))] = struct{}{}
	}
	for _, path := range ex.Files {
		data, err := b.fetcher.ReadFile(path)
		if err != nil {
			return err
		}
		domains, err := parser.ParseDomainLines(bytes.NewReader(data), path)
		if err != nil {
			return err
		}
		for _, d := range domains {
			excludedDomains[d] = struct{}{}
		}
	}

	excludedAttrs := make(map[string]struct{}, len(ex.Attrs))
	for _, a := range ex.Attrs {
		excludedAttrs[strings.ToLower(strings.TrimSpace(a))] = struct{}{}
	}

	// Normalize suffixes to bare root ("cn") and dotted suffix (".cn") for exact+subdomain matching.
	type suffixPair struct {
		root   string
		dotted string
	}
	suffixes := make([]suffixPair, 0, len(ex.Suffixes))
	for _, s := range ex.Suffixes {
		root := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), ".")
		if root == "" {
			continue
		}
		suffixes = append(suffixes, suffixPair{root: root, dotted: "." + root})
	}

	for key, entry := range rough {
		if len(excludedAttrs) > 0 && hasAnyAttr(entry.Attrs, excludedAttrs) {
			delete(rough, key)
			continue
		}
		if entry.Type != parser.RuleTypeDomain && entry.Type != parser.RuleTypeFull {
			continue
		}
		if len(excludedDomains) > 0 {
			if _, hit := excludedDomains[entry.Value]; hit {
				delete(rough, key)
				continue
			}
		}
		for _, sp := range suffixes {
			if entry.Value == sp.root || strings.HasSuffix(entry.Value, sp.dotted) {
				delete(rough, key)
				break
			}
		}
	}
	return nil
}

func hasAnyAttr(entryAttrs []string, banned map[string]struct{}) bool {
	for _, a := range entryAttrs {
		if _, hit := banned[a]; hit {
			return true
		}
	}
	return false
}

// Polish removes redundant domain and full entries already covered by a parent
// domain entry and returns a deterministically sorted slice.
//
// Matching v2fly/domain-list-community semantics: a domain entry with attrs
// trims subdomains with identical attrs and subdomains without attrs; a
// subdomain with attrs is only trimmed by a parent domain carrying identical attrs.
func Polish(rough map[string]*parser.Entry) []*parser.Entry {
	final := make([]*parser.Entry, 0, len(rough))
	candidates := make([]*parser.Entry, 0, len(rough))
	parents := make(map[string]struct{}, len(rough))

	for _, e := range rough {
		switch e.Type {
		case parser.RuleTypeRegexp, parser.RuleTypeKeyword:
			final = append(final, e)
		case parser.RuleTypeDomain:
			parents[e.Value] = struct{}{}
			if len(e.Attrs) > 0 {
				_, domainAndAttrs, _ := strings.Cut(e.Plain, ":")
				parents[domainAndAttrs] = struct{}{}
			}
			candidates = append(candidates, e)
		case parser.RuleTypeFull:
			candidates = append(candidates, e)
		}
	}

	for _, c := range candidates {
		var key string
		if len(c.Attrs) == 0 {
			key = c.Value
		} else {
			_, key, _ = strings.Cut(c.Plain, ":")
		}
		if c.Type == parser.RuleTypeFull {
			// Leading dot allows domain:example.org to trim full:example.org on the first Cut.
			key = "." + key
		}

		redundant := false
		for {
			var ok bool
			_, key, ok = strings.Cut(key, ".")
			if !ok {
				break
			}
			if _, exists := parents[key]; exists {
				redundant = true
				break
			}
		}
		if !redundant {
			final = append(final, c)
		}
	}

	slices.SortFunc(final, func(a, b *parser.Entry) int {
		return strings.Compare(a.Plain, b.Plain)
	})
	return final
}
