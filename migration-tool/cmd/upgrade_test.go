package cmd

import (
	"testing"

	"github.com/utmstack/UTMStackEnterprise/migration-tool/internal/upgrade"
)

func TestInstallerVersionRe(t *testing.T) {
	valid := []string{"v11.3.2", "11.3.2", "v1.2.3.4", "v11.3"}
	for _, v := range valid {
		if !installerVersionRe.MatchString(v) {
			t.Errorf("expected %q to match", v)
		}
	}

	// Anything that could carry shell metacharacters, look like a path, or is
	// not a dotted numeric tag must be rejected before reaching the download
	// command.
	invalid := []string{
		"",
		"v",
		"1",          // no minor component
		"v11",        // no minor component
		"latest",
		"V11.3.2",    // uppercase v
		"v11.3.2 ",   // trailing space
		" v11.3.2",   // leading space
		"v11.-1",
		"v11.3.2-rc1",
		"v11.3.2/evil",
		"/etc/passwd",
		"v11.3.2; rm -rf /",
		"v11.3.2 && evil",
		"v11.3.2|evil",
		"v11.3.2`id`",
		"$(evil)",
		"v11.3.2\nrm -rf /",
	}
	for _, v := range invalid {
		if installerVersionRe.MatchString(v) {
			t.Errorf("expected %q to be rejected, but it matched", v)
		}
	}
}

func TestNormalizeInstallerVersion(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "empty falls back to default", in: "", want: ""},
		{name: "blank falls back to default", in: "   ", want: ""},
		{name: "canonical tag", in: "v11.3.2", want: "v11.3.2"},
		{name: "tag without v is normalized", in: "11.3.2", want: "v11.3.2"},
		{name: "surrounding spaces trimmed", in: " v12.0.1 ", want: "v12.0.1"},
		{name: "shell injection rejected", in: "v11.3.2; rm -rf /", wantErr: true},
		{name: "non-tag rejected", in: "latest", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeInstallerVersion(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got none (value %q)", tc.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("normalizeInstallerVersion(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestInstallerDisplay(t *testing.T) {
	if got := installerDisplay(""); got != upgrade.DefaultInstallerVersion+" (default)" {
		t.Fatalf("installerDisplay(\"\") = %q, want %q", got, upgrade.DefaultInstallerVersion+" (default)")
	}
	if got := installerDisplay("v12.0.1"); got != "v12.0.1" {
		t.Fatalf("installerDisplay(v12.0.1) = %q, want verbatim", got)
	}
}
