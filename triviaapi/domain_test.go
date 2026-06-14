package triviaapi

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests are offline: they exercise the domain wiring and pure string
// helpers. The client's HTTP behaviour is covered in triviaapi_test.go.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "triviaapi" {
		t.Errorf("Scheme = %q, want triviaapi", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "triviaapi" {
		t.Errorf("Identity.Binary = %q, want triviaapi", info.Identity.Binary)
	}
}

func TestClassifyUnsupported(t *testing.T) {
	_, _, err := Domain{}.Classify("anything")
	if err == nil {
		t.Error("Classify: expected error for unsupported input, got nil")
	}
}

func TestLocateUnsupported(t *testing.T) {
	_, err := Domain{}.Locate("question", "abc")
	if err == nil {
		t.Error("Locate: expected error for unsupported type, got nil")
	}
}

func TestDomainRegister(t *testing.T) {
	// Verify the domain is registered via init() and kit.Open succeeds.
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}
	if h == nil {
		t.Fatal("kit.Open returned nil host")
	}
}

func TestJoinCategories(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"science", "science"},
		{"science,history", "science,history"},
		{" science , history ", "science,history"},
		{"", ""},
		{"  ", ""},
	}
	for _, tc := range cases {
		got := joinCategories(tc.in)
		if got != tc.want {
			t.Errorf("joinCategories(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
