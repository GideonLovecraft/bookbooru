// Command build-deb builds the Bookbooru Debian package from a Linux amd64
// binary. It uses only the Go standard library.
//
// Usage: go run ./packaging/build-deb [path-to-linux-binary]
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	app        = "bookbooru"
	arch       = "amd64"
	maintainer = "GideonLovecraft <67388368+GideonLovecraft@users.noreply.github.com>"
)

type archiveFile struct {
	path string
	data []byte
	mode int64
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "VERSION.md")); err == nil {
			if _, err := os.Stat(filepath.Join(dir, "REPOSITORY.md")); err == nil {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("run build-deb from inside the Bookbooru checkout")
		}
		dir = parent
	}
}

func run() error {
	root, err := findRoot()
	if err != nil {
		return err
	}
	version, err := readTrim(root, "VERSION.md")
	if err != nil {
		return err
	}
	version = strings.TrimPrefix(version, "v")
	repo, err := readTrim(root, "REPOSITORY.md")
	if err != nil {
		return err
	}
	binary := filepath.Join(root, "dist", "v"+version, "bookbooru-linux-amd64")
	if len(os.Args) > 1 {
		binary = os.Args[1]
	}
	if len(os.Args) > 2 {
		return fmt.Errorf("usage: go run ./packaging/build-deb [path-to-linux-binary]")
	}

	bin, err := os.ReadFile(binary)
	if err != nil {
		return fmt.Errorf("linux binary not found: %s", binary)
	}
	read := func(rel string) ([]byte, error) {
		return os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	}
	desktop, err := read("packaging/linux/bookbooru.desktop")
	if err != nil {
		return err
	}
	icon128, err := read("web/static/appicon.png")
	if err != nil {
		return err
	}
	icon192, err := read("web/static/icon-192.png")
	if err != nil {
		return err
	}
	readme, err := read("README.md")
	if err != nil {
		return err
	}
	license, err := read("LICENSE")
	if err != nil {
		return err
	}

	files := []archiveFile{
		{"usr/bin/bookbooru", bin, 0o755},
		{"usr/share/applications/bookbooru.desktop", desktop, 0o644},
		{"usr/share/icons/hicolor/128x128/apps/bookbooru.png", icon128, 0o644},
		{"usr/share/icons/hicolor/192x192/apps/bookbooru.png", icon192, 0o644},
		{"usr/share/doc/bookbooru/README.md", readme, 0o644},
		{"usr/share/doc/bookbooru/LICENSE", license, 0o644},
		{"usr/share/doc/bookbooru/copyright", []byte(copyrightText(repo, string(license))), 0o644},
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })

	var installedSize int64
	for _, f := range files {
		installedSize += int64(len(f.data))
	}
	installedSize = installedSize/1024 + 1

	var md5sums strings.Builder
	for _, f := range files {
		sum := md5.Sum(f.data)
		fmt.Fprintf(&md5sums, "%s  %s\n", hex.EncodeToString(sum[:]), f.path)
	}

	control := fmt.Sprintf(`Package: %s
Version: %s
Section: web
Priority: optional
Architecture: %s
Maintainer: %s
Homepage: %s
Installed-Size: %d
Depends: ca-certificates
Recommends: xdg-utils
Description: local tag-first booru for books
 Bookbooru keeps tags, aliases, implications and global tags as the
 organizing model for a self-hosted EPUB, MOBI, AZW3, FB2, PDF and HTML library.
 It includes in-browser readers, read-aloud and PDF OCR support, and
 downloaders for AO3, FanFiction.net, Wattpad, Ficbook and RanobeLIB.
 .
 The web UI is embedded in a single binary; each library is one SQLite
 database and books remain ordinary files in ordinary folders.
`, app, version, arch, maintainer, repo, installedSize)

	controlFiles := []archiveFile{
		{"control", []byte(control), 0o644},
		{"md5sums", []byte(md5sums.String()), 0o644},
	}
	sort.Slice(controlFiles, func(i, j int) bool { return controlFiles[i].path < controlFiles[j].path })
	controlTar, err := tarGz(controlFiles)
	if err != nil {
		return err
	}
	dataTar, err := tarGz(files)
	if err != nil {
		return err
	}

	var deb bytes.Buffer
	now := time.Now().Unix()
	deb.WriteString("!<arch>\n")
	appendArMember(&deb, "debian-binary", []byte("2.0\n"), now)
	appendArMember(&deb, "control.tar.gz", controlTar, now)
	appendArMember(&deb, "data.tar.gz", dataTar, now)

	outPath := filepath.Join(root, "dist", "v"+version,
		fmt.Sprintf("%s-v%s-linux-%s.deb", app, version, arch))
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(outPath, deb.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Println(outPath)
	return nil
}

func readTrim(root, name string) (string, error) {
	b, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

func copyrightText(repo, license string) string {
	license = strings.ReplaceAll(license, "\r\n", "\n")
	license = strings.ReplaceAll(license, "\r", "\n")
	var body strings.Builder
	for _, line := range strings.SplitAfter(license, "\n") {
		if line == "" {
			continue
		}
		body.WriteByte(' ')
		body.WriteString(line)
	}
	return "Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/\n" +
		"Upstream-Name: Bookbooru\n" +
		"Upstream-Contact: " + maintainer + "\n" +
		"Source: " + repo + "\n" +
		"Files: *\n" +
		"Copyright: 2026 GideonLovecraft and contributors\n" +
		"License: AGPL-3.0\n" +
		body.String()
}

func tarGz(files []archiveFile) ([]byte, error) {
	var raw bytes.Buffer
	tw := tar.NewWriter(&raw)
	now := time.Now().Unix()
	dirs := make(map[string]bool)
	for _, f := range files {
		parts := strings.Split(f.path, "/")
		for i := 1; i < len(parts); i++ {
			dirs[strings.Join(parts[:i], "/")] = true
		}
	}
	dirNames := make([]string, 0, len(dirs))
	for dir := range dirs {
		dirNames = append(dirNames, dir)
	}
	sort.Strings(dirNames)
	for _, dir := range dirNames {
		if err := tw.WriteHeader(&tar.Header{
			Name: "./" + dir, Typeflag: tar.TypeDir, Mode: 0o755,
			Uid: 0, Gid: 0, Uname: "root", Gname: "root",
			ModTime: time.Unix(now, 0), Format: tar.FormatGNU,
		}); err != nil {
			return nil, err
		}
	}
	for _, f := range files {
		if err := tw.WriteHeader(&tar.Header{
			Name: "./" + f.path, Typeflag: tar.TypeReg, Mode: f.mode,
			Size: int64(len(f.data)), Uid: 0, Gid: 0,
			Uname: "root", Gname: "root", ModTime: time.Unix(now, 0),
			Format: tar.FormatGNU,
		}); err != nil {
			return nil, err
		}
		if _, err := tw.Write(f.data); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	if _, err := zw.Write(raw.Bytes()); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return gz.Bytes(), nil
}

func appendArMember(buf *bytes.Buffer, name string, data []byte, now int64) {
	fmt.Fprintf(buf, "%-16s%-12d%-6d%-6d%-8s%-10d`\n",
		name+"/", now, 0, 0, "100644", len(data))
	buf.Write(data)
	if len(data)%2 != 0 {
		buf.WriteByte('\n')
	}
}
