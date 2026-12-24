package parser

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/MetaCubeX/meta-rules-dat/internal/config"
)

type inclusion struct {
	source    string
	mustAttrs []string
	banAttrs  []string
}

type parsedV2FlyList struct {
	inclusions   []*inclusion
	entries      []*Entry
	resolving    bool
	resolved     bool
	roughEntries map[string]*Entry
}

// V2FlyDir holds all rule lists loaded from a v2fly/domain-list-community data directory.
type V2FlyDir struct {
	lists map[string]*parsedV2FlyList
}

// LoadV2FlyDir loads and parses all rule files under dir, supporting v2fly
// include directives, attribute filters (@attr / @-attr), and &affiliations.
func LoadV2FlyDir(dir string) (*V2FlyDir, error) {
	d := &V2FlyDir{
		lists: make(map[string]*parsedV2FlyList),
	}

	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		listName := strings.ToUpper(filepath.Base(path))
		if !config.IsValidSiteName(listName) {
			return fmt.Errorf("invalid v2fly list name %q in %q", listName, path)
		}
		return d.loadFile(listName, path)
	})
	if err != nil {
		return nil, fmt.Errorf("load v2fly dir %q: %w", dir, err)
	}

	for name := range d.lists {
		if _, err := d.resolve(name); err != nil {
			return nil, fmt.Errorf("resolve v2fly list %q: %w", name, err)
		}
	}
	return d, nil
}

// ListNames returns all loaded uppercase category names in sorted order.
func (d *V2FlyDir) ListNames() []string {
	names := make([]string, 0, len(d.lists))
	for name := range d.lists {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// RoughEntries returns the resolved, unpolished entry map for name (case-insensitive).
// Callers must not mutate the returned map.
func (d *V2FlyDir) RoughEntries(name string) (map[string]*Entry, bool) {
	pl, ok := d.lists[strings.ToUpper(name)]
	if !ok {
		return nil, false
	}
	return pl.roughEntries, true
}

func (d *V2FlyDir) getOrCreate(name string) *parsedV2FlyList {
	pl, ok := d.lists[name]
	if !ok {
		pl = &parsedV2FlyList{}
		d.lists[name] = pl
	}
	return pl
}

func (d *V2FlyDir) loadFile(listName, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	entries, incs, affs, err := parseV2FlyStream(f, path, true)
	if err != nil {
		return err
	}

	pl := d.getOrCreate(listName)
	pl.entries = append(pl.entries, entries...)
	pl.inclusions = append(pl.inclusions, incs...)
	for affName, affEntries := range affs {
		apl := d.getOrCreate(affName)
		apl.entries = append(apl.entries, affEntries...)
	}
	return nil
}

func (d *V2FlyDir) resolve(name string) (*parsedV2FlyList, error) {
	pl, ok := d.lists[name]
	if !ok {
		return nil, fmt.Errorf("list %q not found", name)
	}
	if pl.resolved {
		return pl, nil
	}
	if pl.resolving {
		return nil, fmt.Errorf("circular inclusion in %q", name)
	}
	pl.resolving = true
	defer func() { pl.resolving = false }()

	rough := make(map[string]*Entry, len(pl.entries))
	for _, e := range pl.entries {
		rough[e.Plain] = e
	}
	for _, inc := range pl.inclusions {
		ipl, err := d.resolve(inc.source)
		if err != nil {
			return nil, fmt.Errorf("resolve inclusion %q: %w", inc.source, err)
		}
		isFullInc := len(inc.mustAttrs) == 0 && len(inc.banAttrs) == 0
		// Filter unpolished entries so selective inclusion retains subdomains
		// whose parent was excluded by the attribute filter.
		for _, ie := range ipl.roughEntries {
			if isFullInc || matchesAttrFilter(ie, inc) {
				rough[ie.Plain] = ie
			}
		}
	}

	pl.roughEntries = rough
	pl.resolved = true
	return pl, nil
}

// LoadV2FlyFile parses a single local v2fly rule file. Any include: directives
// inside the file are resolved recursively from the file's parent directory.
func LoadV2FlyFile(path string) ([]*Entry, error) {
	dir := filepath.Dir(path)
	loader := &lazyV2FlyLoader{
		dir:   dir,
		lists: make(map[string]*parsedV2FlyList),
	}
	pl, err := loader.resolveFile(path)
	if err != nil {
		return nil, err
	}
	entries := make([]*Entry, 0, len(pl.roughEntries))
	for _, e := range pl.roughEntries {
		entries = append(entries, e)
	}
	return entries, nil
}

type lazyV2FlyLoader struct {
	dir   string
	lists map[string]*parsedV2FlyList
}

func (l *lazyV2FlyLoader) resolveFile(path string) (*parsedV2FlyList, error) {
	key := strings.ToUpper(filepath.Base(path))
	return l.resolveByKey(key, path)
}

func (l *lazyV2FlyLoader) resolveByKey(key, path string) (*parsedV2FlyList, error) {
	if pl, ok := l.lists[key]; ok {
		if pl.resolved {
			return pl, nil
		}
		if pl.resolving {
			return nil, fmt.Errorf("circular inclusion in %q", key)
		}
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open v2fly file %q: %w", path, err)
	}
	entries, incs, _, parseErr := parseV2FlyStream(f, path, false)
	f.Close()
	if parseErr != nil {
		return nil, parseErr
	}

	pl := &parsedV2FlyList{
		entries:    entries,
		inclusions: incs,
		resolving:  true,
	}
	l.lists[key] = pl
	defer func() { pl.resolving = false }()

	rough := make(map[string]*Entry, len(pl.entries))
	for _, e := range pl.entries {
		rough[e.Plain] = e
	}
	for _, inc := range pl.inclusions {
		// v2fly data filenames are lowercase (e.g. "geolocation-cn").
		incPath := filepath.Join(l.dir, strings.ToLower(inc.source))
		ipl, err := l.resolveByKey(inc.source, incPath)
		if err != nil {
			return nil, fmt.Errorf("resolve inclusion %q from %q: %w", inc.source, path, err)
		}
		isFullInc := len(inc.mustAttrs) == 0 && len(inc.banAttrs) == 0
		for _, ie := range ipl.roughEntries {
			if isFullInc || matchesAttrFilter(ie, inc) {
				rough[ie.Plain] = ie
			}
		}
	}

	pl.roughEntries = rough
	pl.resolved = true
	return pl, nil
}

// ParseV2Fly parses standalone v2fly rule text without include: resolution.
func ParseV2Fly(r io.Reader, sourceName string) ([]*Entry, error) {
	entries, incs, _, err := parseV2FlyStream(r, sourceName, false)
	if err != nil {
		return nil, err
	}
	if len(incs) > 0 {
		return nil, fmt.Errorf("standalone source %q cannot use include directive %q", sourceName, incs[0].source)
	}
	return entries, nil
}

// ParseV2FlyLine parses a single inline v2fly rule (such as an entry in config add).
func ParseV2FlyLine(line string) (*Entry, error) {
	cleaned, _, _ := strings.Cut(line, "#")
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return nil, fmt.Errorf("empty rule line")
	}
	typ, rest := splitRuleType(cleaned)
	if typ == "include" {
		return nil, fmt.Errorf("include directive is not allowed in add; use from[].include instead")
	}
	e, _, err := parseV2FlyEntry(RuleType(typ), rest, false)
	return e, err
}

func parseV2FlyStream(r io.Reader, sourceName string, allowAffiliations bool) ([]*Entry, []*inclusion, map[string][]*Entry, error) {
	var entries []*Entry
	var incs []*inclusion
	var affMap map[string][]*Entry

	scanner := bufio.NewScanner(r)
	// Raise buffer limit for long regex lines.
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	lineIdx := 0
	for scanner.Scan() {
		lineIdx++
		line, _, _ := strings.Cut(scanner.Text(), "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		typ, rest := splitRuleType(line)
		switch typ {
		case "include":
			inc, err := parseInclusion(rest)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("%s:%d: %w", sourceName, lineIdx, err)
			}
			incs = append(incs, inc)
		case string(RuleTypeDomain), string(RuleTypeFull), string(RuleTypeKeyword), string(RuleTypeRegexp):
			e, affs, err := parseV2FlyEntry(RuleType(typ), rest, allowAffiliations)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("%s:%d: %w", sourceName, lineIdx, err)
			}
			entries = append(entries, e)
			for _, aff := range affs {
				if affMap == nil {
					affMap = make(map[string][]*Entry)
				}
				affMap[aff] = append(affMap[aff], e)
			}
		default:
			return nil, nil, nil, fmt.Errorf("%s:%d: unsupported rule type %q", sourceName, lineIdx, typ)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, nil, nil, fmt.Errorf("%s:%d: %w", sourceName, lineIdx+1, err)
	}
	return entries, incs, affMap, nil
}

func splitRuleType(line string) (string, string) {
	typ, rest, ok := strings.Cut(line, ":")
	if !ok {
		return string(RuleTypeDomain), line
	}
	return strings.ToLower(typ), rest
}

func parseV2FlyEntry(typ RuleType, rule string, allowAffiliations bool) (*Entry, []string, error) {
	parts := strings.Fields(rule)
	if len(parts) == 0 {
		return nil, nil, fmt.Errorf("empty domain rule")
	}

	var attrs []string
	var affs []string
	for _, part := range parts[1:] {
		switch part[0] {
		case '@':
			attrs = append(attrs, part[1:])
		case '&':
			if !allowAffiliations {
				continue
			}
			aff := strings.ToUpper(part[1:])
			if !config.IsValidSiteName(aff) {
				return nil, nil, fmt.Errorf("invalid affiliation %q", aff)
			}
			affs = append(affs, aff)
		default:
			return nil, nil, fmt.Errorf("unknown field %q", part)
		}
	}

	e, err := NewEntry(typ, parts[0], attrs)
	if err != nil {
		return nil, nil, err
	}
	return e, affs, nil
}

func parseInclusion(rule string) (*inclusion, error) {
	parts := strings.Fields(rule)
	if len(parts) == 0 {
		return nil, fmt.Errorf("empty inclusion")
	}
	inc := &inclusion{source: strings.ToUpper(parts[0])}
	if !config.IsValidSiteName(inc.source) {
		return nil, fmt.Errorf("invalid included list name %q", inc.source)
	}

	for _, part := range parts[1:] {
		switch part[0] {
		case '@':
			attr := strings.ToLower(part[1:])
			if battr, ok := strings.CutPrefix(attr, "-"); ok {
				if !ValidateAttrChars(battr) {
					return nil, fmt.Errorf("invalid ban attribute %q", battr)
				}
				inc.banAttrs = append(inc.banAttrs, battr)
			} else {
				if !ValidateAttrChars(attr) {
					return nil, fmt.Errorf("invalid must attribute %q", attr)
				}
				inc.mustAttrs = append(inc.mustAttrs, attr)
			}
		case '&':
			return nil, fmt.Errorf("affiliation is not allowed on inclusion")
		default:
			return nil, fmt.Errorf("unknown field %q", part)
		}
	}
	return inc, nil
}

func matchesAttrFilter(entry *Entry, inc *inclusion) bool {
	if len(entry.Attrs) == 0 {
		return len(inc.mustAttrs) == 0
	}
	for _, m := range inc.mustAttrs {
		if !slices.Contains(entry.Attrs, m) {
			return false
		}
	}
	for _, b := range inc.banAttrs {
		if slices.Contains(entry.Attrs, b) {
			return false
		}
	}
	return true
}
