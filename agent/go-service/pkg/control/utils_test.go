package control

import "testing"

func TestNormalizeControlType(t *testing.T) {
	testCases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "playcover canonical",
			raw:  "PlayCover",
			want: CONTROL_TYPE_PLAYCOVER,
		},
		{
			name: "play cover alias",
			raw:  "play_cover",
			want: CONTROL_TYPE_PLAYCOVER,
		},
		{
			name: "adb trim and lowercase",
			raw:  "  Adb ",
			want: CONTROL_TYPE_ADB,
		},
		{
			name: "win32 canonical",
			raw:  "win32",
			want: CONTROL_TYPE_WIN32,
		},
		{
			name: "unsupported remains empty",
			raw:  "desktop",
			want: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeControlType(tc.raw); got != tc.want {
				t.Fatalf("normalizeControlType(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestParseControlTypeInfo(t *testing.T) {
	testCases := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{
			name: "json playcover",
			raw:  `{"type":"PlayCover"}`,
			want: CONTROL_TYPE_PLAYCOVER,
		},
		{
			name: "json play cover alias",
			raw:  `{"type":"play_cover"}`,
			want: CONTROL_TYPE_PLAYCOVER,
		},
		{
			name: "fallback playcover token",
			raw:  `controller=playcover host=127.0.0.1`,
			want: CONTROL_TYPE_PLAYCOVER,
		},
		{
			name: "fallback adb token",
			raw:  `controller=adb serial=emulator-5554`,
			want: CONTROL_TYPE_ADB,
		},
		{
			name:    "unsupported type",
			raw:     `{"type":"desktop"}`,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseControlTypeInfo(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("parseControlTypeInfo(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestADBLikeControlType(t *testing.T) {
	if !isADBLikeControlType(CONTROL_TYPE_ADB) {
		t.Fatalf("expected ADB to be treated as ADB-like")
	}
	if !isADBLikeControlType(CONTROL_TYPE_PLAYCOVER) {
		t.Fatalf("expected PlayCover to be treated as ADB-like")
	}
	if isADBLikeControlType(CONTROL_TYPE_WIN32) {
		t.Fatalf("did not expect Win32 to be treated as ADB-like")
	}
}

func TestDisplayControlType(t *testing.T) {
	testCases := []struct {
		raw  string
		want string
	}{
		{raw: CONTROL_TYPE_ADB, want: "ADB"},
		{raw: CONTROL_TYPE_PLAYCOVER, want: "PlayCover"},
		{raw: CONTROL_TYPE_WIN32, want: "Win32"},
		{raw: CONTROL_TYPE_WLROOTS, want: "Wlroots"},
		{raw: "unknown", want: "unknown"},
	}

	for _, tc := range testCases {
		if got := displayControlType(tc.raw); got != tc.want {
			t.Fatalf("displayControlType(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}
