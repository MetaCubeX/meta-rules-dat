// 7z-zstd-header compresses a plain 7z header in place with Zstd level 17.
// Put 7-Zip ZS on PATH or set SEVENZIP to its executable name or path.
//
//	go build 7z-zstd-header.go
//	7z a archive.7z -mhc=off files/
//	7z-zstd-header archive.7z
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"os"
	"os/exec"
	"path/filepath"
)

var le = binary.LittleEndian

func find7Zip() (string, error) {
	if tool := os.Getenv("SEVENZIP"); tool != "" {
		path, err := exec.LookPath(tool)
		if err != nil {
			return "", fmt.Errorf("SEVENZIP: %w", err)
		}
		return path, nil
	}
	for _, name := range []string{"7z", "7zz", "7za", "7zzs"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", errors.New("7-Zip ZS not found on PATH; set SEVENZIP to its executable")
}

// The fixed 7z start header gives the data length and the trailing header CRC.
func split(b []byte) (data, header []byte, err error) {
	if len(b) < 33 || string(b[:6]) != "7z\xbc\xaf\x27\x1c" ||
		crc32.ChecksumIEEE(b[12:32]) != le.Uint32(b[8:]) {
		return nil, nil, errors.New("invalid 7z start header")
	}
	n, size := le.Uint64(b[12:]), le.Uint64(b[20:])
	if n >= uint64(len(b)-32) || size != uint64(len(b)-32)-n ||
		crc32.ChecksumIEEE(b[32+n:]) != le.Uint32(b[28:]) {
		return nil, nil, errors.New("invalid 7z next header")
	}
	return b[32 : 32+n], b[32+n:], nil
}

// 7z encodes the number of following low bytes in the leading one bits.
func number(n uint64) []byte {
	b := le.AppendUint64(nil, n)
	for i := 0; i < 8; i++ {
		if n < 1<<(7*(i+1)) {
			return append([]byte{byte(0xff<<(8-i)) | byte(n>>(8*i))}, b[:i]...)
		}
	}
	return append([]byte{0xff}, b...)
}

func run(path string) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	data, header, err := split(src)
	if err != nil {
		return err
	}
	if header[0] == 0x17 && bytes.Contains(header, []byte{0x24, 4, 0xf7, 0x11, 1, 5, 1, 5, 17}) {
		fmt.Println("Already Zstd 17")
		return nil
	}
	if header[0] != 1 {
		return errors.New("expected an uncompressed header (-mhc=off)")
	}

	tool, err := find7Zip()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp(filepath.Dir(path), ".7z-zstd-header-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	tmp := filepath.Join(dir, "header.7z")
	cmd := exec.Command(tool, "a", "-t7z", "-m0=ZSTD:x17", "-mhc=off", "-siheader", "-bso0", tmp)
	cmd.Stdin, cmd.Stderr = bytes.NewReader(header), os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: could not compress header with Zstd, check SEVENZIP: %w", tool, err)
	}
	single, err := os.ReadFile(tmp)
	if err != nil {
		return err
	}
	frame, meta, err := split(single)
	if err != nil {
		return err
	}

	// Reuse 7-Zip's stream description. Move the single file's CRC from
	// SubStreamsInfo into UnpackInfo and set PackPos after the original data.
	crc := append([]byte{0x0a, 1}, src[28:32]...)
	end := append([]byte{0, 8}, crc...)
	end = append(end, 0, 0, 5)
	streams, _, ok := bytes.Cut(meta, end)
	if !ok || !bytes.HasPrefix(streams, []byte{1, 4, 6, 0}) ||
		!bytes.Contains(streams, []byte{0x24, 4, 0xf7, 0x11, 1}) {
		return errors.New("unexpected 7-Zip ZS stream format")
	}
	desc := append([]byte{0x17, 6}, number(uint64(len(data)))...)
	desc = append(desc, streams[4:]...)
	desc = append(desc, crc...)
	desc = append(desc, 0, 0)

	out := append(src[:32+len(data)], frame...)
	le.PutUint64(out[12:], uint64(len(out)-32))
	le.PutUint64(out[20:], uint64(len(desc)))
	le.PutUint32(out[28:], crc32.ChecksumIEEE(desc))
	le.PutUint32(out[8:], crc32.ChecksumIEEE(out[12:32]))
	out = append(out, desc...)
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	dest := filepath.Join(dir, "result.7z")
	if err := os.WriteFile(dest, out, info.Mode().Perm()); err != nil {
		return err
	}
	// Listing checks the encoded header without decompressing the solid data.
	check := exec.Command(tool, "l", "-bso0", dest)
	check.Stderr = os.Stderr
	if err := check.Run(); err != nil {
		return err
	}
	if err := os.Rename(dest, path); err != nil {
		return err
	}
	fmt.Printf("Zstd 17 header: %d -> %d bytes\n", len(header), len(frame)+len(desc))
	return nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <archive.7z>\n", filepath.Base(os.Args[0]))
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
