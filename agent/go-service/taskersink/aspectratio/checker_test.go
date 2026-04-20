package aspectratio

import (
	"testing"

	"github.com/MaaXYZ/MaaEnd/agent/go-service/pkg/control"
)

func TestUsesExactResolutionCheck(t *testing.T) {
	testCases := []struct {
		name string
		typ  string
		want bool
	}{
		{
			name: "adb uses exact resolution",
			typ:  control.CONTROL_TYPE_ADB,
			want: true,
		},
		{
			name: "playcover uses exact resolution",
			typ:  control.CONTROL_TYPE_PLAYCOVER,
			want: true,
		},
		{
			name: "win32 uses aspect ratio only",
			typ:  control.CONTROL_TYPE_WIN32,
			want: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := usesExactResolutionCheck(tc.typ); got != tc.want {
				t.Fatalf("usesExactResolutionCheck(%q) = %v, want %v", tc.typ, got, tc.want)
			}
		})
	}
}

func TestDisplayControllerType(t *testing.T) {
	if got := displayControllerType(control.CONTROL_TYPE_PLAYCOVER); got != "PlayCover" {
		t.Fatalf("displayControllerType(playcover) = %q, want %q", got, "PlayCover")
	}
}
