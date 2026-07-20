package main

import (
	"testing"

	"github.com/go-rod/rod/lib/devices"
)

func TestNormalizeDevice(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"iPhoneX", "iphonex"},
		{"iphone-x", "iphonex"},
		{"iphone_x", "iphonex"},
		{"iPhone X", "iphonex"},
		{"IPAD.PRO", "ipadpro"},
	} {
		if got := normalizeDevice(tc.in); got != tc.want {
			t.Errorf("normalizeDevice(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDeviceKeysAreNormalized(t *testing.T) {
	// A key that isn't already in normalized form is unreachable: lookups go
	// through normalizeDevice, so "iPhone-X" as a key could never be hit.
	for name := range deviceList {
		if got := normalizeDevice(name); got != name {
			t.Errorf("device key %q is not normalized (want %q)", name, got)
		}
	}
	if len(deviceList) == 0 {
		t.Fatal("no devices registered")
	}
}

func TestDeviceScreensAreSane(t *testing.T) {
	for name, d := range deviceList {
		if d.Screen.Vertical.Width <= 0 || d.Screen.Vertical.Height <= 0 {
			t.Errorf("%s has an empty portrait screen", name)
		}
		if d.Screen.DevicePixelRatio <= 0 {
			t.Errorf("%s has a non-positive device pixel ratio", name)
		}
	}
}

func TestPhonesAreNarrowerThanLaptops(t *testing.T) {
	phone := deviceList["iphone"]
	laptop := deviceList["laptopmdpi"]
	if phone.Screen.Vertical.Width >= laptop.Screen.Vertical.Width {
		t.Errorf("iphone (%d) should be narrower than laptopmdpi (%d)",
			phone.Screen.Vertical.Width, laptop.Screen.Vertical.Width)
	}
}

func TestLandscapeSwapsOrientation(t *testing.T) {
	d := deviceList["iphone"]
	portrait := d.MetricsEmulation()
	land := d.Landscape().MetricsEmulation()
	if land.Width <= land.Height {
		t.Errorf("landscape should be wider than tall, got %dx%d", land.Width, land.Height)
	}
	if portrait.Width >= portrait.Height {
		t.Errorf("portrait should be taller than wide, got %dx%d", portrait.Width, portrait.Height)
	}
}

func TestApplyEmulationIgnoresEmptyState(t *testing.T) {
	// Must short-circuit before touching the nil page.
	applyEmulation(nil, nil)
	applyEmulation(nil, &State{})
	applyEmulation(nil, &State{Emulate: "no-such-device"})
}

func TestEmulatedDeviceCarriesAUserAgent(t *testing.T) {
	// A bare viewport wouldn't change the UA; emulation must, so UA sniffing
	// and touch-only CSS see a phone.
	for _, name := range []string{"iphone", "pixel2", "ipad"} {
		if deviceList[name].UserAgent == "" {
			t.Errorf("%s has no user agent", name)
		}
	}
	if devices.Clear.UserAgent != "" {
		t.Error("the clear device should carry no user agent")
	}
}
