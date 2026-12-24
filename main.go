package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/MetaCubeX/meta-rules-dat/internal/compiler"
	"github.com/MetaCubeX/meta-rules-dat/internal/config"
	"github.com/MetaCubeX/meta-rules-dat/internal/processor"
	"github.com/MetaCubeX/meta-rules-dat/internal/source"
)

func main() {
	var (
		configPath string
		outputPath string
		timeout    time.Duration
	)
	flag.StringVar(&configPath, "c", "", "Path to YAML build config")
	flag.StringVar(&outputPath, "o", "", "Path to output geosite .dat file")
	flag.DurationVar(&timeout, "timeout", 2*time.Minute, "Overall build timeout")
	flag.Parse()

	if configPath == "" || outputPath == "" {
		fmt.Fprintln(os.Stderr, "usage: go run . -c <config.yaml> -o <output.dat>")
		os.Exit(2)
	}

	if err := run(configPath, outputPath, timeout); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(configPath, outputPath string, timeout time.Duration) error {
	start := time.Now()
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	fetcher := source.NewFetcher(nil)
	defer fetcher.Close()

	res, err := processor.Build(ctx, cfg, fetcher)
	if err != nil {
		return err
	}

	if err := compiler.WriteGeoSiteDat(outputPath, res.Sites); err != nil {
		return err
	}

	ruleNames := make([]string, 0, len(res.RuleEntryCounts))
	for name := range res.RuleEntryCounts {
		ruleNames = append(ruleNames, name)
	}
	slices.Sort(ruleNames)

	fmt.Printf("built %s: %d sites, %d total entries (%s)\n",
		outputPath, len(res.Sites), res.TotalEntryCount, time.Since(start).Round(time.Millisecond))
	for _, name := range ruleNames {
		fmt.Printf("  %-20s %d\n", name, res.RuleEntryCounts[name])
	}
	return nil
}
