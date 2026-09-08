package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestPatchManifestCoversEveryPatchedFile guards the regen contract: any Go
// file carrying a `PATCH (<id>)` marker must be listed under that patch id in
// .printing-press-patches.json. A patch that is coded but not indexed is
// exactly what a regeneration would lose. Listed files may legitimately be
// absent — some patches record files they removed.
func TestPatchManifestCoversEveryPatchedFile(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, ".printing-press-patches.json"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var manifest struct {
		Patches []struct {
			ID    string   `json:"id"`
			Files []string `json:"files"`
		} `json:"patches"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	listed := map[string]map[string]bool{} // id -> files
	for _, p := range manifest.Patches {
		if _, dup := listed[p.ID]; dup {
			t.Errorf("duplicate patch id %q", p.ID)
		}
		listed[p.ID] = map[string]bool{}
		for _, f := range p.Files {
			listed[p.ID][f] = true
		}
	}

	marker := regexp.MustCompile(`PATCH \(([a-z0-9-]+)`)
	err = filepath.WalkDir(filepath.Join(root, "internal"), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		for _, m := range marker.FindAllSubmatch(src, -1) {
			id := string(m[1])
			// printing-press#NNNN markers cite upstream issues, not local ids.
			if strings.HasPrefix(id, "printing-press") {
				continue
			}
			files, ok := listed[id]
			if !ok {
				t.Errorf("%s references unknown patch id %q", rel, id)
				continue
			}
			if !files[rel] {
				t.Errorf("%s carries PATCH (%s) but is not listed under that patch in the manifest", rel, id)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".printing-press-patches.json")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not locate repo root")
		}
		dir = parent
	}
}
