package parser

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestV2FlyDirInclusionsAndAffiliations(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"base-a": `
# comment
example.com @cn @ads @cn
full:api.example.com @!cn
sub.example.com &extra-site
keyword:tracker
regexp:^foo\.[0-9]+$
`,
		"derived": `
include:base-a @cn @-ads
include:base-a @!cn
`,
		"filtered": `
include:base-a @-!cn
`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	d, err := LoadV2FlyDir(dir)
	if err != nil {
		t.Fatalf("LoadV2FlyDir: %v", err)
	}

	// derived should include only api.example.com (@!cn) since example.com has @ads (banned).
	derived, ok := d.RoughEntries("derived")
	if !ok {
		t.Fatal("missing derived list")
	}
	if len(derived) != 1 {
		t.Fatalf("derived entries = %d, want 1 (%v)", len(derived), derived)
	}
	if _, ok := derived["full:api.example.com:@!cn"]; !ok {
		t.Fatalf("derived missing full:api.example.com:@!cn: %v", derived)
	}

	// filtered (@-!cn) should include everything except api.example.com.
	filtered, _ := d.RoughEntries("filtered")
	if _, hasBanned := filtered["full:api.example.com:@!cn"]; hasBanned {
		t.Fatalf("filtered should exclude @!cn entry")
	}
	if _, hasCN := filtered["domain:example.com:@ads,@cn"]; !hasCN {
		t.Fatalf("filtered missing sorted attrs entry: %v", filtered)
	}

	// &extra-site affiliation should create EXTRA-SITE containing sub.example.com.
	extra, ok := d.RoughEntries("extra-site")
	if !ok {
		t.Fatal("missing affiliated list extra-site")
	}
	if _, ok := extra["domain:sub.example.com"]; !ok {
		t.Fatalf("extra-site missing affiliated entry: %v", extra)
	}
}

func TestV2FlyCycleDetection(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "a"), []byte("include:b\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "b"), []byte("include:a\n"), 0o644)

	if _, err := LoadV2FlyDir(dir); err == nil {
		t.Fatal("expected cycle error from LoadV2FlyDir")
	}
	if _, err := LoadV2FlyFile(filepath.Join(dir, "a")); err == nil {
		t.Fatal("expected cycle error from LoadV2FlyFile")
	}
}

func TestV2FlyDirDuplicateListError(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "dup"), []byte("a.example.com\n"), 0o644)
	_ = os.WriteFile(filepath.Join(sub, "dup"), []byte("b.example.com\n"), 0o644)

	if _, err := LoadV2FlyDir(dir); err == nil {
		t.Fatal("expected duplicate list error from LoadV2FlyDir, got nil")
	}
}

func TestLoadV2FlyFileResolvesSiblingIncludes(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "child"), []byte("foo.cn @cn\nbar.com @!cn\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "parent"), []byte("include:child @-!cn\nbaz.cn\n"), 0o644)

	entries, err := LoadV2FlyFile(filepath.Join(dir, "parent"))
	if err != nil {
		t.Fatalf("LoadV2FlyFile: %v", err)
	}
	plains := make([]string, 0, len(entries))
	for _, e := range entries {
		plains = append(plains, e.Plain)
	}
	slices.Sort(plains)
	want := []string{"domain:baz.cn", "domain:foo.cn:@cn"}
	if !slices.Equal(plains, want) {
		t.Fatalf("got %v, want %v", plains, want)
	}
}

func TestParseFormats(t *testing.T) {
	dnsmasqInput := `
# comment
server=/265.com/114.114.114.114
server=/.Example.ORG/114.114.114.114
address=/ignored.com/0.0.0.0
`
	dm, err := ParseDnsmasq(strings.NewReader(dnsmasqInput), "dnsmasq")
	if err != nil {
		t.Fatalf("ParseDnsmasq: %v", err)
	}
	if len(dm) != 2 || dm[0].Value != "265.com" || dm[1].Value != "example.org" {
		t.Fatalf("unexpected dnsmasq output: %+v", dm)
	}

	hostsInput := `
### comment
0.0.0.0 telemetry.microsoft.com # inline
127.0.0.1 localhost
0.0.0.0 0.0.0.0
127.0.0.1 ADS.MSN.COM alias.msn.com localhost
::1 ipv6.ignored
`
	hs, err := ParseHosts(strings.NewReader(hostsInput), "hosts")
	if err != nil {
		t.Fatalf("ParseHosts: %v", err)
	}
	if len(hs) != 3 || hs[0].Value != "telemetry.microsoft.com" || hs[1].Value != "ads.msn.com" || hs[2].Value != "alias.msn.com" {
		t.Fatalf("unexpected hosts output: %+v", hs)
	}

	trackerInput := `
http://1337.abcvg.info:80/announce
http://207.241.226.111:6969/announce
udp://[2001:db8::1]:6969/announce
wss://Tracker.Example.NET:443/announce
not a url
`
	tr, err := ParseTracker(strings.NewReader(trackerInput), "tracker")
	if err != nil {
		t.Fatalf("ParseTracker: %v", err)
	}
	if len(tr) != 2 || tr[0].Value != "1337.abcvg.info" || tr[1].Value != "tracker.example.net" {
		t.Fatalf("unexpected tracker output: %+v", tr)
	}
}
