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

func TestDeviceListResolves(t *testing.T) {
	// every advertised name must resolve, or `rodney emulate <name>` prints a
	// list containing names it then rejects
	for _, name := range deviceNames() {
		if _, ok := deviceList[name]; !ok {
			t.Errorf("advertised device %q does not resolve", name)
		}
	}
	if len(deviceNames()) == 0 {
		t.Fatal("no devices registered")
	}
}

func TestDeviceScreensAreSane(t *testing.T) {
	// a device with a zero-width screen would emulate to a 0px viewport and
	// every layout assertion after it would be meaningless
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
	// nil page would panic if these did not short-circuit
	applyEmulation(nil, nil)
	applyEmulation(nil, &State{})
	applyEmulation(nil, &State{Emulate: "no-such-device"})
}

func TestEmulatedDeviceCarriesAUserAgent(t *testing.T) {
	// the point of emulate over a bare viewport: UA sniffing and touch-only CSS
	// must see a phone too
	for _, name := range []string{"iphone", "pixel2", "ipad"} {
		if deviceList[name].UserAgent == "" {
			t.Errorf("%s has no user agent", name)
		}
	}
	if devices.Clear.UserAgent != "" {
		t.Error("the clear device should carry no user agent")
	}
}
