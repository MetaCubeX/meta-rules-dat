package parser

import (
	"bufio"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"strings"

	"github.com/MetaCubeX/meta-rules-dat/internal/config"
)

// ParseByFormat dispatches parsing according to format (empty defaults to v2fly).
func ParseByFormat(r io.Reader, format, sourceName string) ([]*Entry, error) {
	switch format {
	case "", config.FormatV2Fly:
		return ParseV2Fly(r, sourceName)
	case config.FormatDnsmasq:
		return ParseDnsmasq(r, sourceName)
	case config.FormatHosts:
		return ParseHosts(r, sourceName)
	case config.FormatTracker:
		return ParseTracker(r, sourceName)
	default:
		return nil, fmt.Errorf("unsupported format %q for %q", format, sourceName)
	}
}

// ParseDnsmasq extracts domains from dnsmasq server=/<domain>/... directives.
func ParseDnsmasq(r io.Reader, sourceName string) ([]*Entry, error) {
	var entries []*Entry
	scanner := bufio.NewScanner(r)
	lineIdx := 0
	for scanner.Scan() {
		lineIdx++
		line, _, _ := strings.Cut(scanner.Text(), "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		rest, ok := strings.CutPrefix(line, "server=/")
		if !ok {
			continue
		}
		domain, _, ok := strings.Cut(rest, "/")
		if !ok {
			continue
		}
		domain = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(domain)), ".")
		if !ValidateDomainName(domain) {
			continue
		}
		e, err := NewEntry(RuleTypeDomain, domain, nil)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", sourceName, lineIdx, err)
		}
		entries = append(entries, e)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s:%d: %w", sourceName, lineIdx+1, err)
	}
	return entries, nil
}

// ParseHosts extracts domains from hosts-format lines beginning with 0.0.0.0 or 127.0.0.1.
func ParseHosts(r io.Reader, sourceName string) ([]*Entry, error) {
	var entries []*Entry
	scanner := bufio.NewScanner(r)
	lineIdx := 0
	for scanner.Scan() {
		lineIdx++
		line, _, _ := strings.Cut(scanner.Text(), "#")
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		if fields[0] != "0.0.0.0" && fields[0] != "127.0.0.1" {
			continue
		}
		domain := strings.ToLower(fields[1])
		if domain == "localhost" || domain == "localdomain" || domain == "0.0.0.0" {
			continue
		}
		if _, err := netip.ParseAddr(domain); err == nil {
			continue
		}
		if !ValidateDomainName(domain) {
			continue
		}
		e, err := NewEntry(RuleTypeDomain, domain, nil)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", sourceName, lineIdx, err)
		}
		entries = append(entries, e)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s:%d: %w", sourceName, lineIdx+1, err)
	}
	return entries, nil
}

// ParseTracker extracts domain hostnames from tracker announce URLs, ignoring IP literals.
func ParseTracker(r io.Reader, sourceName string) ([]*Entry, error) {
	var entries []*Entry
	scanner := bufio.NewScanner(r)
	lineIdx := 0
	for scanner.Scan() {
		lineIdx++
		line, _, _ := strings.Cut(scanner.Text(), "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		u, err := url.Parse(line)
		if err != nil || u.Host == "" {
			continue
		}
		host := strings.ToLower(u.Hostname())
		if host == "" {
			continue
		}
		if _, err := netip.ParseAddr(host); err == nil {
			continue
		}
		if !ValidateDomainName(host) {
			continue
		}
		e, err := NewEntry(RuleTypeDomain, host, nil)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", sourceName, lineIdx, err)
		}
		entries = append(entries, e)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s:%d: %w", sourceName, lineIdx+1, err)
	}
	return entries, nil
}

// ParseDomainLines reads a plain newline-separated list of domains (ignoring
// comments and blank lines), typically used for exclude files.
func ParseDomainLines(r io.Reader, sourceName string) ([]string, error) {
	var domains []string
	scanner := bufio.NewScanner(r)
	lineIdx := 0
	for scanner.Scan() {
		lineIdx++
		line, _, _ := strings.Cut(scanner.Text(), "#")
		line = strings.ToLower(strings.TrimSpace(line))
		if line == "" {
			continue
		}
		domains = append(domains, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s:%d: %w", sourceName, lineIdx+1, err)
	}
	return domains, nil
}
