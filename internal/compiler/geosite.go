package compiler

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/MetaCubeX/meta-rules-dat/internal/parser"
	"github.com/MetaCubeX/meta-rules-dat/internal/processor"
	"google.golang.org/protobuf/encoding/protowire"
)

// Proto3 enum values from v2ray routercommon.Domain.Type.
const (
	protoDomainPlain      uint64 = 0
	protoDomainRegex      uint64 = 1
	protoDomainRootDomain uint64 = 2
	protoDomainFull       uint64 = 3
)

// MarshalGeoSiteList serializes sites into the V2Ray GeoSiteList protobuf wire format.
func MarshalGeoSiteList(sites []processor.Site) ([]byte, error) {
	var out []byte
	var siteBuf []byte
	var domainBuf []byte
	var attrBuf []byte

	for _, site := range sites {
		siteBuf = siteBuf[:0]
		if site.Name != "" {
			siteBuf = protowire.AppendTag(siteBuf, 1, protowire.BytesType)
			siteBuf = protowire.AppendString(siteBuf, site.Name)
		}

		for _, entry := range site.Entries {
			domainBuf = domainBuf[:0]
			dt, err := mapDomainType(entry.Type)
			if err != nil {
				return nil, fmt.Errorf("site %q entry %q: %w", site.Name, entry.Plain, err)
			}
			// Proto3 omits enum fields set to the zero value (Plain = 0).
			if dt != 0 {
				domainBuf = protowire.AppendTag(domainBuf, 1, protowire.VarintType)
				domainBuf = protowire.AppendVarint(domainBuf, dt)
			}
			if entry.Value != "" {
				domainBuf = protowire.AppendTag(domainBuf, 2, protowire.BytesType)
				domainBuf = protowire.AppendString(domainBuf, entry.Value)
			}
			for _, attr := range entry.Attrs {
				attrBuf = attrBuf[:0]
				if attr != "" {
					attrBuf = protowire.AppendTag(attrBuf, 1, protowire.BytesType)
					attrBuf = protowire.AppendString(attrBuf, attr)
				}
				// typed_value.bool_value (field 2) is inside a oneof and always encoded.
				attrBuf = protowire.AppendTag(attrBuf, 2, protowire.VarintType)
				attrBuf = protowire.AppendVarint(attrBuf, 1)

				domainBuf = protowire.AppendTag(domainBuf, 3, protowire.BytesType)
				domainBuf = protowire.AppendBytes(domainBuf, attrBuf)
			}

			siteBuf = protowire.AppendTag(siteBuf, 2, protowire.BytesType)
			siteBuf = protowire.AppendBytes(siteBuf, domainBuf)
		}

		out = protowire.AppendTag(out, 1, protowire.BytesType)
		out = protowire.AppendBytes(out, siteBuf)
	}

	return out, nil
}

func mapDomainType(t parser.RuleType) (uint64, error) {
	switch t {
	case parser.RuleTypeKeyword:
		return protoDomainPlain, nil
	case parser.RuleTypeRegexp:
		return protoDomainRegex, nil
	case parser.RuleTypeDomain:
		return protoDomainRootDomain, nil
	case parser.RuleTypeFull:
		return protoDomainFull, nil
	default:
		return 0, fmt.Errorf("unknown rule type %q", t)
	}
}

// WriteGeoSiteDat serializes sites and writes the resulting .dat file to path,
// creating parent directories as needed.
func WriteGeoSiteDat(path string, sites []processor.Site) error {
	data, err := MarshalGeoSiteList(sites)
	if err != nil {
		return err
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create output dir %q: %w", dir, err)
		}
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %q: %w", path, err)
	}
	return nil
}
