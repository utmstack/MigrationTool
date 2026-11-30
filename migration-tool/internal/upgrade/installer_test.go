package upgrade

import (
	"testing"

	"github.com/utmstack/UTMStackEnterprise/migration-tool/internal/domain"
)

func TestInstallerVersionDefaultsToPinnedV11(t *testing.T) {
	u := New(domain.InstanceConfig{Host: "h"}, nil, "b.yml")
	if got := u.InstallerVersion(); got != "v11.3.2" {
		t.Fatalf("InstallerVersion() = %q, want default %q", got, "v11.3.2")
	}
}

func TestInstallerVersionExplicit(t *testing.T) {
	u := NewWithInstallerVersion(domain.InstanceConfig{Host: "h"}, nil, "b.yml", "v11.4.0")
	if got := u.InstallerVersion(); got != "v11.4.0" {
		t.Fatalf("InstallerVersion() = %q, want %q", got, "v11.4.0")
	}
}

func TestInstallerURL(t *testing.T) {
	cases := []struct {
		name string
		u    *Upgrader
		want string
	}{
		{
			name: "default pins v11.3.2",
			u:    New(domain.InstanceConfig{Host: "h"}, nil, "b.yml"),
			want: "https://github.com/utmstack/UTMStack/releases/download/v11.3.2/installer",
		},
		{
			name: "explicit version",
			u:    NewWithInstallerVersion(domain.InstanceConfig{Host: "h"}, nil, "b.yml", "v12.0.1"),
			want: "https://github.com/utmstack/UTMStack/releases/download/v12.0.1/installer",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.u.InstallerURL(); got != tc.want {
				t.Fatalf("InstallerURL() = %q, want %q", got, tc.want)
			}
		})
	}
}
