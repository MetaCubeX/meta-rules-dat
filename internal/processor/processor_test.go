package processor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/MetaCubeX/meta-rules-dat/internal/config"
	"github.com/MetaCubeX/meta-rules-dat/internal/parser"
)

type stubFetcher struct {
	urls       map[string][]byte
	prefetched []string
}

func (s *stubFetcher) Prefetch(_ context.Context, urls []string) error {
	s.prefetched = append([]string(nil), urls...)
	return nil
}

func (s *stubFetcher) FetchURL(_ context.Context, rawURL string) ([]byte, error) {
	data, ok := s.urls[rawURL]
	if !ok {
		return nil, fmt.Errorf("unexpected URL %q", rawURL)
	}
	return data, nil
}

func (s *stubFetcher) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func TestPolishAttributeSemantics(t *testing.T) {
	lines := []string{
		"example.com",
		"sub.example.com",          // redundant: covered by example.com
		"full:example.com",         // redundant: covered by example.com
		"cn.example.com @cn",       // kept: child has @cn while parent has no attr
		"tagged.org @cn",
		"a.tagged.org @cn",         // redundant: same attr as parent
		"b.tagged.org",             // redundant: unattributed child covered by parent with attr
		"c.tagged.org @!cn",        // kept: different attr
		"full:tagged.org @cn",      // redundant: covered by tagged.org @cn
		"keyword:example",          // kept: keyword never pruned
		"regexp:^.*\\.example\\.com$", // kept: regexp never pruned
	}

	rough := make(map[string]*parser.Entry, len(lines))
	for _, line := range lines {
		e, err := parser.ParseV2FlyLine(line)
		if err != nil {
			t.Fatalf("ParseV2FlyLine(%q): %v", line, err)
		}
		rough[e.Plain] = e
	}

	got := Polish(rough)
	plains := make([]string, 0, len(got))
	for _, e := range got {
		plains = append(plains, e.Plain)
	}

	want := []string{
		"domain:c.tagged.org:@!cn",
		"domain:cn.example.com:@cn",
		"domain:example.com",
		"domain:tagged.org:@cn",
		"keyword:example",
		"regexp:^.*\\.example\\.com$",
	}
	if !slices.Equal(plains, want) {
		t.Fatalf("Polish() =\n%v\nwant:\n%v", plains, want)
	}
}

func TestBuildPipeline(t *testing.T) {
	dir := t.TempDir()
	baseDir := filepath.Join(dir, "data")
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(baseDir, "cn"), []byte("top\nfoo.top\nkeep.cn\n"), 0o644)
	_ = os.WriteFile(filepath.Join(baseDir, "proxy"), []byte("good.com\nlocal.cn\ncn-tagged.com @cn\n"), 0o644)
	_ = os.WriteFile(filepath.Join(baseDir, "untouched"), []byte("unchanged.org\n"), 0o644)

	gfwFile := filepath.Join(dir, "gfw.txt")
	_ = os.WriteFile(gfwFile, []byte("sub.good.com\nblocked.org\nblocked.cn\n"), 0o644)

	removeFile := filepath.Join(dir, "cn-remove.txt")
	_ = os.WriteFile(removeFile, []byte("# exclude TLD without dropping foo.top\ntop\n"), 0o644)

	cfg := &config.Config{
		Base: baseDir,
		Rules: map[string]config.Rule{
			"gfw": {
				From: []config.Source{{File: gfwFile}},
			},
			"cn": {
				From:    []config.Source{{Base: "cn"}},
				Exclude: config.Exclude{Files: []string{removeFile}},
			},
			"proxy": {
				From: []config.Source{
					{Base: "proxy"},
					{Include: "gfw"},
				},
				Add: []string{"extra.net"},
				Exclude: config.Exclude{
					Attrs:    []string{"cn"},
					Suffixes: []string{".cn"},
				},
			},
			"as-full-test": {
				From: []config.Source{{File: gfwFile, AsFull: true}},
			},
		},
	}

	res, err := Build(context.Background(), cfg, &stubFetcher{})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	byName := make(map[string][]string, len(res.Sites))
	for _, s := range res.Sites {
		for _, e := range s.Entries {
			byName[s.Name] = append(byName[s.Name], e.Plain)
		}
	}

	// Excluding "top" before dedupe must preserve "foo.top".
	if want := []string{"domain:foo.top", "domain:keep.cn"}; !slices.Equal(byName["CN"], want) {
		t.Fatalf("CN = %v, want %v", byName["CN"], want)
	}
	// proxy should drop @cn, *.cn, and redundant sub.good.com.
	if want := []string{"domain:blocked.org", "domain:extra.net", "domain:good.com"}; !slices.Equal(byName["PROXY"], want) {
		t.Fatalf("PROXY = %v, want %v", byName["PROXY"], want)
	}
	if want := []string{"domain:unchanged.org"}; !slices.Equal(byName["UNTOUCHED"], want) {
		t.Fatalf("UNTOUCHED = %v, want %v", byName["UNTOUCHED"], want)
	}
	if want := []string{"full:blocked.cn", "full:blocked.org", "full:sub.good.com"}; !slices.Equal(byName["AS-FULL-TEST"], want) {
		t.Fatalf("AS-FULL-TEST = %v, want %v", byName["AS-FULL-TEST"], want)
	}
}

func TestBuildMinEntriesFailure(t *testing.T) {
	cfg := &config.Config{
		Rules: map[string]config.Rule{
			"cn": {
				Add:        []string{"example.cn"},
				MinEntries: 10,
			},
		},
	}
	if _, err := Build(context.Background(), cfg, &stubFetcher{}); err == nil {
		t.Fatal("expected min_entries error, got nil")
	}
}

func TestBuildCircularIncludeFailure(t *testing.T) {
	cfg := &config.Config{
		Rules: map[string]config.Rule{
			"a": {From: []config.Source{{Include: "b"}}},
			"b": {From: []config.Source{{Include: "a"}}},
		},
	}
	if _, err := Build(context.Background(), cfg, &stubFetcher{}); err == nil {
		t.Fatal("expected circular include error, got nil")
	}
}

func TestBuildURLSource(t *testing.T) {
	const rawURL = "https://example.invalid/china.conf"
	fetcher := &stubFetcher{
		urls: map[string][]byte{
			rawURL: []byte("server=/example.cn/114.114.114.114\n"),
		},
	}
	cfg := &config.Config{
		Rules: map[string]config.Rule{
			"cn": {From: []config.Source{{URL: rawURL, Format: config.FormatDnsmasq}}},
		},
	}

	res, err := Build(context.Background(), cfg, fetcher)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !slices.Equal(fetcher.prefetched, []string{rawURL}) {
		t.Fatalf("prefetched = %v, want [%s]", fetcher.prefetched, rawURL)
	}
	if len(res.Sites) != 1 || len(res.Sites[0].Entries) != 1 || res.Sites[0].Entries[0].Plain != "domain:example.cn" {
		t.Fatalf("unexpected sites: %+v", res.Sites)
	}
}
