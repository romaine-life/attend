// Package compare records the Go package's answers for the Rust crate's comparison
// (rust/tests/compare.rs, ATT-145): with CMP_DIR set it writes every case and the Go's
// answer to $CMP_DIR/attend.json; without it, it does nothing.
package compare

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"forgejo.romaine.life/ordos/attend"
)

func TestRecord(t *testing.T) {
	dir := os.Getenv("CMP_DIR")
	if dir == "" {
		t.Skip("CMP_DIR not set")
	}
	const window, child = "97ed869e-0667-4b4e-ab8e-d898b5e15d3e", "3b480464-1060-4b45-9f35-17af91242019"
	type answer struct {
		ID         string `json:"id"`
		Window     string `json:"window"`
		Marked     string `json:"marked"`
		Attended   bool   `json:"attended"`
		Unattended bool   `json:"unattended"`
	}
	var cases []answer
	for _, marked := range []string{"1", "0", "", "2", " 1", "0 ", "true", "01"} {
		for _, win := range []string{"", window, child, "x", window + " "} {
			for _, id := range []string{"", window, child, "x", " "} {
				env := func(name string) string {
					if name == "CLAUDE_CODE_SESSION_ATTENDED" {
						return marked
					}
					return ""
				}
				cases = append(cases, answer{id, win, marked, attend.Attended(id, win, env), attend.Unattended(id, win, env)})
			}
		}
	}
	data, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "attend.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d cases recorded", len(cases))
}
