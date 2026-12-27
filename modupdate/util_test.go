package modupdate

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestModInfoRejectsOversizedCompressedEntry(t *testing.T) {
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	entry, err := archive.Create("example/info.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte(`{"name":"example","padding":"` + strings.Repeat("x", maxModInfoBytes) + `"}`)); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if info := modInfoRead("", buf.Bytes()); info != nil {
		t.Fatalf("oversized info.json accepted: %+v", info)
	}
}

func TestIsBaseMod(t *testing.T) {
	bundledMods := []string{"base", "elevated-rails", "quality", "space-age", "recycler"}
	for _, name := range bundledMods {
		if !IsBaseMod(name) {
			t.Errorf("expected %q to be treated as a bundled mod", name)
		}
	}

	if IsBaseMod("some-portal-mod") {
		t.Error("expected a portal mod not to be treated as bundled")
	}
}

func TestGetCompletedDownloadCount(t *testing.T) {
	downloads := []downloadData{
		{Name: "a", Complete: true},
		{Name: "b", Complete: false},
		{Name: "c", Complete: true},
	}

	if got := getCompletedDownloadCount(downloads); got != 2 {
		t.Fatalf("expected 2 completed downloads, got %d", got)
	}
}

func TestResetModInfoCacheClearsEntries(t *testing.T) {
	ModInfoLock.Lock()
	modInfoCache = map[string]modPortalFullData{
		"dep": {Name: "dep"},
	}
	ModInfoLock.Unlock()

	resetModInfoCache()

	ModInfoLock.Lock()
	defer ModInfoLock.Unlock()
	if len(modInfoCache) != 0 {
		t.Fatalf("expected empty mod info cache after reset, got %d entries", len(modInfoCache))
	}
}

func TestModInfoIgnoresSimilarlyNamedFiles(t *testing.T) {
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	for _, name := range []string{"example/other-info.json", "example/nested/info.json", "example/info.json"} {
		entry, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.NewEncoder(entry).Encode(modZipInfo{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	info := modInfoRead("", buf.Bytes())
	if info == nil || info.Name != "example/info.json" {
		t.Fatalf("selected wrong mod metadata: %+v", info)
	}
}
