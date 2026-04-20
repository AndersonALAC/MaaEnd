// Copyright (c) 2026 Harry Huang
package control

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	maa "github.com/MaaXYZ/maa-framework-go/v4"
	"github.com/rs/zerolog/log"
)

/* ******** Controller Type ******** */

// GetControlType retrieves the control type of the given controller by parsing its info string.
func GetControlType(ctrl *maa.Controller) (string, error) {
	infoStr, err := ctrl.GetInfo()
	if err != nil {
		return "", err
	}
	log.Info().Str("controllerInfo", infoStr).Msg("Fetched controller info")
	if infoStr == "" {
		return "", fmt.Errorf("empty controller info")
	}

	controlType, err := parseControlTypeInfo(infoStr)
	if err != nil {
		return "", err
	}
	CachedControlType = controlType
	return controlType, nil
}

const (
	CONTROL_TYPE_WIN32     = "win32"
	CONTROL_TYPE_WLROOTS   = "wlroots"
	CONTROL_TYPE_ADB       = "adb"
	CONTROL_TYPE_PLAYCOVER = "playcover"
)

var CachedControlType string = ""

func normalizeControlType(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case CONTROL_TYPE_WIN32:
		return CONTROL_TYPE_WIN32
	case CONTROL_TYPE_WLROOTS:
		return CONTROL_TYPE_WLROOTS
	case CONTROL_TYPE_ADB:
		return CONTROL_TYPE_ADB
	case CONTROL_TYPE_PLAYCOVER, "play_cover":
		return CONTROL_TYPE_PLAYCOVER
	default:
		return ""
	}
}

// NormalizeControlType canonicalizes controller type strings from PI env, controller info, and fallback logs.
func NormalizeControlType(raw string) string {
	return normalizeControlType(raw)
}

func parseControlTypeInfo(infoStr string) (string, error) {
	type maaControllerInfo struct {
		Type string `json:"type"`
	}

	var info maaControllerInfo
	if err := json.Unmarshal([]byte(infoStr), &info); err == nil {
		if normalized := normalizeControlType(info.Type); normalized != "" {
			return normalized, nil
		}
		if info.Type == "" {
			return "", fmt.Errorf("controller type is empty in parsed info")
		}
		return "", fmt.Errorf("unsupported controller type: %s", info.Type)
	}

	lowerInfo := strings.ToLower(infoStr)
	for _, rawType := range []string{
		CONTROL_TYPE_PLAYCOVER,
		"play_cover",
		CONTROL_TYPE_WIN32,
		CONTROL_TYPE_WLROOTS,
		CONTROL_TYPE_ADB,
	} {
		if strings.Contains(lowerInfo, rawType) {
			return normalizeControlType(rawType), nil
		}
	}
	return "", fmt.Errorf("failed to parse controller info: %s", infoStr)
}

func isADBLikeControlType(controlType string) bool {
	switch normalizeControlType(controlType) {
	case CONTROL_TYPE_ADB, CONTROL_TYPE_PLAYCOVER:
		return true
	default:
		return false
	}
}

// IsADBLikeControlType reports whether the controller should follow the mobile/ADB path.
func IsADBLikeControlType(controlType string) bool {
	return isADBLikeControlType(controlType)
}

func displayControlType(controlType string) string {
	switch normalizeControlType(controlType) {
	case CONTROL_TYPE_ADB:
		return "ADB"
	case CONTROL_TYPE_PLAYCOVER:
		return "PlayCover"
	case CONTROL_TYPE_WIN32:
		return "Win32"
	case CONTROL_TYPE_WLROOTS:
		return "Wlroots"
	default:
		return controlType
	}
}

// DisplayControlType returns the user-facing controller label.
func DisplayControlType(controlType string) string {
	return displayControlType(controlType)
}

/* ******** Screen Diagonal Size ******** */

// GetScreenDiagonalSize calculates the diagonal size of the screen based on the controller's raw resolution,
// which can be used for dynamic adjustments in control logic.
//
// When failed to get the diagonal size, or the diagonal size is less than 800.0,
// it will fallback to the default value 800.0 (640x480).
func GetScreenDiagonalSize(ctrl *maa.Controller) float64 {
	const FALLBACK = 800.0

	if ctrl == nil {
		return FALLBACK
	}

	rawWidth, rawHeight, err := ctrl.GetResolution()
	if err != nil || rawWidth <= 0 || rawHeight <= 0 {
		return FALLBACK
	}

	diagonal := math.Hypot(float64(rawWidth), float64(rawHeight))
	return max(diagonal, FALLBACK)
}
