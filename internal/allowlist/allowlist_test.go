package allowlist

import (
	"os"
	"path/filepath"
	"testing"
)

func TestContains_Hit_AC31(t *testing.T) {
	// AC-3.1
	set, err := ParseCSV("acme/widgets,acme/gadgets")
	if err != nil {
		t.Fatal(err)
	}
	if !set.Contains("acme/widgets") {
		t.Fatal("AC-3.1: expected Contains(acme/widgets) == true")
	}
}

func TestContains_MissAndEmpty_AC32(t *testing.T) {
	// AC-3.2
	set, err := ParseCSV("acme/widgets,acme/gadgets")
	if err != nil {
		t.Fatal(err)
	}
	if set.Contains("evil/other") {
		t.Fatal("AC-3.2: expected miss for evil/other")
	}
	if set.Contains("") {
		t.Fatal("AC-3.2: empty full name must not be contained")
	}
}

func TestParseFile_CommentsAndBlanks_AC33(t *testing.T) {
	// AC-3.3
	dir := t.TempDir()
	path := filepath.Join(dir, "allowlist.txt")
	content := "# comment\n\nacme/widgets\n# another\nacme/gadgets\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	set, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if set.Len() != 2 {
		t.Fatalf("AC-3.3: expected 2 members, got %d", set.Len())
	}
	if !set.Contains("acme/widgets") || !set.Contains("acme/gadgets") {
		t.Fatal("AC-3.3: expected both repos present")
	}
}

func TestParseCSV_InvalidFormat_AC_Review(t *testing.T) {
	for _, bad := range []string{"nosh slash", "owner/", "/repo", "a/b/c"} {
		if _, err := ParseCSV(bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}
