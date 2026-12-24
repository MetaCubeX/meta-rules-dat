package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRepoConfigs(t *testing.T) {
	for _, rel := range []string{
		"../../configs/geosite.yaml",
		"../../configs/geosite-lite.yaml",
		"../../configs/example.yaml",
	} {
		if _, err := Load(rel); err != nil {
			t.Fatalf("Load(%q) failed: %v", rel, err)
		}
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(p, []byte("unknown_key: true\nrules: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(p); err == nil {
		t.Fatal("expected error for unknown YAML field, got nil")
	}
}

func TestValidateErrors(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
	}{
		{
			name: "empty config",
			cfg:  Config{},
		},
		{
			name: "duplicate case-insensitive rule names",
			cfg: Config{
				Rules: map[string]Rule{
					"cn": {Add: []string{"example.cn"}},
					"CN": {Add: []string{"example.cn"}},
				},
			},
		},
		{
			name: "source with multiple targets",
			cfg: Config{
				Rules: map[string]Rule{
					"cn": {From: []Source{{URL: "https://a", File: "b"}}},
				},
			},
		},
		{
			name: "source with no targets",
			cfg: Config{
				Rules: map[string]Rule{
					"cn": {From: []Source{{Format: FormatHosts}}},
				},
			},
		},
		{
			name: "format set on base source",
			cfg: Config{
				Base: "./community/data",
				Rules: map[string]Rule{
					"cn": {From: []Source{{Base: "cn", Format: FormatV2Fly}}},
				},
			},
		},
		{
			name: "base source without top-level base",
			cfg: Config{
				Rules: map[string]Rule{
					"cn": {From: []Source{{Base: "cn"}}},
				},
			},
		},
		{
			name: "unknown include without base",
			cfg: Config{
				Rules: map[string]Rule{
					"proxy": {From: []Source{{Include: "missing"}}},
				},
			},
		},
		{
			name: "unsupported format",
			cfg: Config{
				Rules: map[string]Rule{
					"cn": {From: []Source{{File: "a.yaml", Format: "clash"}}},
				},
			},
		},
		{
			name: "negative min_entries",
			cfg: Config{
				Rules: map[string]Rule{
					"cn": {Add: []string{"example.cn"}, MinEntries: -1},
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.cfg.Validate(); err == nil {
				t.Fatalf("expected validation error for %s, got nil", tc.name)
			}
		})
	}
}
