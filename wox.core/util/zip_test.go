package util

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/saracen/fastzip"
)

// TestUnzipContainsExistingSymlink covers the pre-existing-link archive escape.
func TestUnzipContainsExistingSymlink(t *testing.T) {
	destination := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(destination, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	source := writeTestZip(t, map[string]string{"link/private.txt": "overwritten"})
	err := Unzip(source, destination)
	if !errors.Is(err, fastzip.ErrSymlinkEscapesChroot) {
		t.Fatalf("expected a contained extraction error, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(outside, "private.txt")); !os.IsNotExist(err) {
		t.Fatalf("archive wrote outside the destination: %v", err)
	}
}

// TestUnzipRejectsEscapingSymlink prevents one archive from preparing a later escape.
func TestUnzipRejectsEscapingSymlink(t *testing.T) {
	source := filepath.Join(t.TempDir(), "symlink.wox")
	file, err := os.Create(source)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	header := &zip.FileHeader{Name: "link", Method: zip.Store}
	header.SetMode(os.ModeSymlink | 0777)
	entry, err := writer.CreateHeader(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = entry.Write([]byte("../../outside")); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err = file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Unzip(source, t.TempDir()); !errors.Is(err, fastzip.ErrSymlinkEscapesChroot) {
		t.Fatalf("expected rejection of an escaping symlink, got %v", err)
	}
}

// TestUnzipWindowsSeparators reproduces plugin packages built with Windows paths.
func TestUnzipWindowsSeparators(t *testing.T) {
	entries := map[string]string{
		"plugin.json":                           "{}",
		`images\`:                               "",
		`images\app.png`:                        "icon",
		`dependencies\wox_plugin\__init__.py`:   "sdk",
		`dependencies/wox_plugin\models/api.py`: "model",
		"normal/file.txt":                       "normal",
	}
	source := writeTestZip(t, entries)
	destination := filepath.Join(t.TempDir(), "plugin")
	if err := Unzip(source, destination); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"plugin.json":                           "{}",
		"images/app.png":                        "icon",
		"dependencies/wox_plugin/__init__.py":   "sdk",
		"dependencies/wox_plugin/models/api.py": "model",
		"normal/file.txt":                       "normal",
	} {
		got, err := os.ReadFile(filepath.Join(destination, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Fatalf("%s: got %q, want %q", name, got, want)
		}
	}
}

// TestUnzipRejectsUnsafePaths ensures separator compatibility cannot escape the destination.
func TestUnzipRejectsUnsafePaths(t *testing.T) {
	for _, name := range []string{
		"../outside.txt", `..\outside.txt`, `images\..\..\outside.txt`,
		"/outside.txt", `\outside.txt`, `C:\outside.txt`, `\\server\share\outside.txt`,
	} {
		t.Run(name, func(t *testing.T) {
			source := writeTestZip(t, map[string]string{"valid.txt": "valid", name: "outside"})
			destination := filepath.Join(t.TempDir(), "plugin")
			if err := Unzip(source, destination); err == nil {
				t.Fatal("expected an invalid path error")
			}
			if _, err := os.Stat(destination); !os.IsNotExist(err) {
				t.Fatalf("extraction wrote files before validating paths: %v", err)
			}
		})
	}
}

// writeTestZip creates an archive without normalizing its entry names.
func writeTestZip(t *testing.T, entries map[string]string) string {
	t.Helper()
	source := filepath.Join(t.TempDir(), "plugin.wox")
	file, err := os.Create(source)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	writer := zip.NewWriter(file)
	for name, content := range entries {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		if name[len(name)-1] == '\\' {
			header.SetMode(os.ModeDir | 0755)
		}
		entry, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return source
}
