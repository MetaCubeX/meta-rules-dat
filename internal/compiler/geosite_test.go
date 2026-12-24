package compiler

import (
	"slices"
	"testing"

	"github.com/MetaCubeX/meta-rules-dat/internal/parser"
	"github.com/MetaCubeX/meta-rules-dat/internal/processor"
	"google.golang.org/protobuf/encoding/protowire"
)

func TestMarshalGeoSiteListWireFormat(t *testing.T) {
	entries := make([]*parser.Entry, 0, 4)
	for _, line := range []string{
		"keyword:ads",
		"regexp:^foo\\.bar$",
		"example.com @cn @ads",
		"full:exact.example.org",
	} {
		e, err := parser.ParseV2FlyLine(line)
		if err != nil {
			t.Fatal(err)
		}
		entries = append(entries, e)
	}

	raw, err := MarshalGeoSiteList([]processor.Site{{Name: "TEST", Entries: entries}})
	if err != nil {
		t.Fatalf("MarshalGeoSiteList: %v", err)
	}

	// Decode using protowire and assert every field matches routercommon.GeoSiteList.
	num, typ, n := protowire.ConsumeTag(raw)
	if n < 0 || num != 1 || typ != protowire.BytesType {
		t.Fatalf("outer tag = (%d, %v, %d), want (1, Bytes, >0)", num, typ, n)
	}
	siteBytes, m := protowire.ConsumeBytes(raw[n:])
	if m < 0 || n+m != len(raw) {
		t.Fatalf("outer bytes length mismatch")
	}

	var siteName string
	type decodedDomain struct {
		typ   uint64
		val   string
		attrs []string
	}
	var domains []decodedDomain

	for len(siteBytes) > 0 {
		num, typ, n := protowire.ConsumeTag(siteBytes)
		if n < 0 {
			t.Fatal("invalid site tag")
		}
		siteBytes = siteBytes[n:]
		switch num {
		case 1:
			v, m := protowire.ConsumeString(siteBytes)
			if m < 0 {
				t.Fatal("invalid country_code")
			}
			siteName = v
			siteBytes = siteBytes[m:]
		case 2:
			db, m := protowire.ConsumeBytes(siteBytes)
			if m < 0 {
				t.Fatal("invalid domain bytes")
			}
			siteBytes = siteBytes[m:]
			var d decodedDomain
			for len(db) > 0 {
				dn, dt, dnLen := protowire.ConsumeTag(db)
				if dnLen < 0 {
					t.Fatal("invalid domain tag")
				}
				db = db[dnLen:]
				switch dn {
				case 1:
					v, vm := protowire.ConsumeVarint(db)
					if vm < 0 {
						t.Fatal("invalid domain type")
					}
					d.typ = v
					db = db[vm:]
				case 2:
					v, vm := protowire.ConsumeString(db)
					if vm < 0 {
						t.Fatal("invalid domain value")
					}
					d.val = v
					db = db[vm:]
				case 3:
					ab, am := protowire.ConsumeBytes(db)
					if am < 0 {
						t.Fatal("invalid attr bytes")
					}
					db = db[am:]
					var key string
					var bval uint64
					for len(ab) > 0 {
						an, _, anLen := protowire.ConsumeTag(ab)
						ab = ab[anLen:]
						switch an {
						case 1:
							v, vm := protowire.ConsumeString(ab)
							key = v
							ab = ab[vm:]
						case 2:
							v, vm := protowire.ConsumeVarint(ab)
							bval = v
							ab = ab[vm:]
						default:
							t.Fatalf("unexpected attr field %d", an)
						}
					}
					if bval != 1 {
						t.Fatalf("attr %q bool_value = %d, want 1", key, bval)
					}
					d.attrs = append(d.attrs, key)
				default:
					t.Fatalf("unexpected domain field %d (wire %v)", dn, dt)
				}
			}
			domains = append(domains, d)
		default:
			t.Fatalf("unexpected site field %d (wire %v)", num, typ)
		}
	}

	if siteName != "TEST" {
		t.Fatalf("siteName = %q, want TEST", siteName)
	}
	if len(domains) != 4 {
		t.Fatalf("decoded %d domains, want 4", len(domains))
	}
	if domains[0].typ != 0 || domains[0].val != "ads" {
		t.Fatalf("domains[0] = %+v", domains[0])
	}
	if domains[1].typ != 1 || domains[1].val != `^foo\.bar$` {
		t.Fatalf("domains[1] = %+v", domains[1])
	}
	if domains[2].typ != 2 || domains[2].val != "example.com" || !slices.Equal(domains[2].attrs, []string{"ads", "cn"}) {
		t.Fatalf("domains[2] = %+v", domains[2])
	}
	if domains[3].typ != 3 || domains[3].val != "exact.example.org" {
		t.Fatalf("domains[3] = %+v", domains[3])
	}
}
