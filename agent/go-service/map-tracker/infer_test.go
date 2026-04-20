package maptracker

import (
	"testing"

	"github.com/MaaXYZ/MaaEnd/agent/go-service/pkg/control"
)

func TestMiniMapCropConfigUsesADBLikeProfileForPlayCover(t *testing.T) {
	got := miniMapCropConfig(control.CONTROL_TYPE_PLAYCOVER)
	want := miniMapCropConfig(control.CONTROL_TYPE_ADB)
	if got != want {
		t.Fatalf("miniMapCropConfig(playcover) = %+v, want %+v", got, want)
	}
}

func TestPointerCropConfigUsesADBLikeProfileForPlayCover(t *testing.T) {
	got := pointerCropConfig(control.CONTROL_TYPE_PLAYCOVER)
	want := pointerCropConfig(control.CONTROL_TYPE_ADB)
	if got != want {
		t.Fatalf("pointerCropConfig(playcover) = %+v, want %+v", got, want)
	}
}
