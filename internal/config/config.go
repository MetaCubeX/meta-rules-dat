package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Format constants identify supported upstream rule file formats.
const (
	FormatV2Fly   = "v2fly"
	FormatDnsmasq = "dnsmasq"
	FormatHosts   = "hosts"
	FormatTracker = "tracker"
)

// Config defines a single geosite.dat build target.
type Config struct {
	Base  string          `yaml:"base,omitempty"`
	Rules map[string]Rule `yaml:"rules"`
}

// Rule declares how a single geosite category is assembled.
type Rule struct {
	From       []Source `yaml:"from,omitempty"`
	Add        []string `yaml:"add,omitempty"`
	Exclude    Exclude  `yaml:"exclude,omitempty"`
	MinEntries int      `yaml:"min_entries,omitempty"`
}

// Source identifies one input for a rule. Exactly one of URL, File, Base, or
// Include must be set.
type Source struct {
	URL     string `yaml:"url,omitempty"`
	File    string `yaml:"file,omitempty"`
	Base    string `yaml:"base,omitempty"`
	Include string `yaml:"include,omitempty"`
	Format  string `yaml:"format,omitempty"`
	AsFull  bool   `yaml:"as_full,omitempty"`
}

// Exclude filters entries out of a rule before deduplication.
type Exclude struct {
	Domains  []string `yaml:"domains,omitempty"`
	Files    []string `yaml:"files,omitempty"`
	Attrs    []string `yaml:"attrs,omitempty"`
	Suffixes []string `yaml:"suffixes,omitempty"`
}

// Load parses and validates a YAML build config from path.
func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config %q: %w", path, err)
	}
	defer f.Close()

	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)

	var cfg Config
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("decode config %q: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config %q: %w", path, err)
	}
	return &cfg, nil
}

// Validate checks structural invariants across the config.
func (c *Config) Validate() error {
	if c.Base == "" && len(c.Rules) == 0 {
		return fmt.Errorf("config must set base or define at least one rule")
	}

	normalizedRules := make(map[string]string, len(c.Rules))
	for name := range c.Rules {
		upper := strings.ToUpper(name)
		if !IsValidSiteName(upper) {
			return fmt.Errorf("invalid rule name %q", name)
		}
		if prev, dup := normalizedRules[upper]; dup {
			return fmt.Errorf("duplicate rule name %q and %q (case-insensitive)", prev, name)
		}
		normalizedRules[upper] = name
	}

	for name, rule := range c.Rules {
		if len(rule.From) == 0 && len(rule.Add) == 0 {
			return fmt.Errorf("rule %q: must specify at least one from source or add entry", name)
		}
		if rule.MinEntries < 0 {
			return fmt.Errorf("rule %q: min_entries must be non-negative", name)
		}
		for i, src := range rule.From {
			if err := c.validateSource(name, i, src, normalizedRules); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *Config) validateSource(ruleName string, idx int, src Source, ruleNames map[string]string) error {
	setCount := 0
	if src.URL != "" {
		setCount++
	}
	if src.File != "" {
		setCount++
	}
	if src.Base != "" {
		setCount++
	}
	if src.Include != "" {
		setCount++
	}
	if setCount != 1 {
		return fmt.Errorf("rule %q: from[%d] must set exactly one of url, file, base, include", ruleName, idx)
	}

	switch src.Format {
	case "", FormatV2Fly, FormatDnsmasq, FormatHosts, FormatTracker:
	default:
		return fmt.Errorf("rule %q: from[%d] has unsupported format %q", ruleName, idx, src.Format)
	}

	if (src.Base != "" || src.Include != "") && src.Format != "" {
		return fmt.Errorf("rule %q: from[%d] cannot set format on base or include source", ruleName, idx)
	}
	if src.Base != "" {
		if c.Base == "" {
			return fmt.Errorf("rule %q: from[%d] uses base %q but top-level base is empty", ruleName, idx, src.Base)
		}
		if !IsValidSiteName(strings.ToUpper(src.Base)) {
			return fmt.Errorf("rule %q: from[%d] has invalid base site name %q", ruleName, idx, src.Base)
		}
	}
	if src.Include != "" {
		upper := strings.ToUpper(src.Include)
		if !IsValidSiteName(upper) {
			return fmt.Errorf("rule %q: from[%d] has invalid include site name %q", ruleName, idx, src.Include)
		}
		if _, ok := ruleNames[upper]; !ok && c.Base == "" {
			return fmt.Errorf("rule %q: from[%d] includes unknown rule %q", ruleName, idx, src.Include)
		}
	}
	return nil
}

// RemoteURLs returns the deduplicated list of remote URLs referenced by the config.
func (c *Config) RemoteURLs() []string {
	seen := make(map[string]struct{})
	var urls []string
	for _, rule := range c.Rules {
		for _, src := range rule.From {
			if src.URL != "" {
				if _, ok := seen[src.URL]; !ok {
					seen[src.URL] = struct{}{}
					urls = append(urls, src.URL)
				}
			}
		}
	}
	return urls
}

// IsValidSiteName reports whether name is a valid uppercase geosite category identifier.
func IsValidSiteName(name string) bool {
	if name == "" {
		return false
	}
	for i := range name {
		c := name[i]
		if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '!' || c == '-' {
			continue
		}
		return false
	}
	return true
}
