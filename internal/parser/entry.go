package parser

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// RuleType identifies the matching semantics of a geosite domain entry.
type RuleType string

const (
	RuleTypeDomain  RuleType = "domain"
	RuleTypeFull    RuleType = "full"
	RuleTypeKeyword RuleType = "keyword"
	RuleTypeRegexp  RuleType = "regexp"

	maxDomainLen = 253
	maxLabelLen  = 63
)

// Entry represents a single normalized geosite rule.
type Entry struct {
	Type  RuleType
	Value string
	Attrs []string
	// Plain is the canonical string form ("type:value" or "type:value:@a,@b")
	// used for deduplication and deterministic sorting.
	Plain string
}

// NewEntry validates and normalizes a rule entry.
func NewEntry(typ RuleType, value string, attrs []string) (*Entry, error) {
	e := &Entry{Type: typ}
	switch typ {
	case RuleTypeRegexp:
		if _, err := regexp.Compile(value); err != nil {
			return nil, fmt.Errorf("invalid regexp %q: %w", value, err)
		}
		e.Value = value
	case RuleTypeDomain, RuleTypeFull:
		v := strings.ToLower(value)
		if !ValidateDomainName(v) {
			return nil, fmt.Errorf("invalid domain %q", value)
		}
		e.Value = v
	case RuleTypeKeyword:
		v := strings.ToLower(value)
		if !ValidateDomainChars(v) {
			return nil, fmt.Errorf("invalid keyword %q", value)
		}
		e.Value = v
	default:
		return nil, fmt.Errorf("unknown rule type %q", typ)
	}

	if len(attrs) > 0 {
		norm := make([]string, 0, len(attrs))
		for _, a := range attrs {
			la := strings.ToLower(a)
			if !ValidateAttrChars(la) {
				return nil, fmt.Errorf("invalid attribute %q", a)
			}
			norm = append(norm, la)
		}
		slices.Sort(norm)
		e.Attrs = slices.Compact(norm)
	}

	e.Plain = formatPlain(e.Type, e.Value, e.Attrs)
	return e, nil
}

// AsFull returns a copy of e converted from domain to full matching, or e
// unchanged if it is already non-domain.
func (e *Entry) AsFull() *Entry {
	if e.Type != RuleTypeDomain {
		return e
	}
	cp := &Entry{
		Type:  RuleTypeFull,
		Value: e.Value,
		Attrs: slices.Clone(e.Attrs),
		Plain: formatPlain(RuleTypeFull, e.Value, e.Attrs),
	}
	return cp
}

func formatPlain(typ RuleType, value string, attrs []string) string {
	var b strings.Builder
	b.Grow(len(typ) + 1 + len(value) + len(attrs)*6)
	b.WriteString(string(typ))
	b.WriteByte(':')
	b.WriteString(value)
	for i, attr := range attrs {
		if i == 0 {
			b.WriteByte(':')
		} else {
			b.WriteByte(',')
		}
		b.WriteByte('@')
		b.WriteString(attr)
	}
	return b.String()
}

// ValidateDomainChars reports whether s contains only valid lowercase DNS label characters and dots.
func ValidateDomainChars(s string) bool {
	if s == "" {
		return false
	}
	for i := range s {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '.' || c == '-' {
			continue
		}
		return false
	}
	return true
}

// ValidateDomainName reports whether domain is a syntactically valid lowercase DNS name.
func ValidateDomainName(domain string) bool {
	if !ValidateDomainChars(domain) || len(domain) > maxDomainLen {
		return false
	}
	for label := range strings.SplitSeq(domain, ".") {
		if label == "" || len(label) > maxLabelLen || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
	}
	return true
}

// ValidateAttrChars reports whether attr is a valid lowercase v2fly attribute name.
func ValidateAttrChars(attr string) bool {
	if attr == "" {
		return false
	}
	for i := range attr {
		c := attr[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '!' {
			continue
		}
		return false
	}
	return true
}
