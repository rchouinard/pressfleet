package images

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// TestManifestPHPApproved catches an unverified branch that reached the
// manifest by hand or through an update proposed before the approved list.
func TestManifestPHPApproved(t *testing.T) {
	data, err := os.ReadFile("approved-php.json")
	if err != nil {
		t.Fatal(err)
	}
	var approved []string
	if err := json.Unmarshal(data, &approved); err != nil {
		t.Fatalf("approved-php.json: %v", err)
	}
	var m struct {
		PHP []struct {
			Version string `json:"version"`
		} `json:"php"`
	}
	if err := json.Unmarshal(Manifest(), &m); err != nil {
		t.Fatalf("manifest.json: %v", err)
	}
	for _, p := range m.PHP {
		if !slices.Contains(approved, p.Version) {
			t.Errorf("manifest.json lists PHP %s, which is not in approved-php.json", p.Version)
		}
	}
}
