package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/devices"
)

// Keys are normalizeDevice's output form, so "iphone-x", "iPhoneX" and
// "iphonex" all resolve to one entry.
var deviceList = map[string]devices.Device{
	"iphone4":            devices.IPhone4,
	"iphone5":            devices.IPhone5orSE,
	"iphonese":           devices.IPhone5orSE,
	"iphone6":            devices.IPhone6or7or8,
	"iphone7":            devices.IPhone6or7or8,
	"iphone8":            devices.IPhone6or7or8,
	"iphone8plus":        devices.IPhone6or7or8Plus,
	"iphonex":            devices.IPhoneX,
	"iphone":             devices.IPhoneX, // the unqualified default
	"blackberryz30":      devices.BlackBerryZ30,
	"nexus4":             devices.Nexus4,
	"nexus5":             devices.Nexus5,
	"nexus5x":            devices.Nexus5X,
	"nexus6":             devices.Nexus6,
	"nexus6p":            devices.Nexus6P,
	"nexus7":             devices.Nexus7,
	"nexus10":            devices.Nexus10,
	"pixel2":             devices.Pixel2,
	"pixel2xl":           devices.Pixel2XL,
	"lgoptimusl70":       devices.LGOptimusL70,
	"nokian9":            devices.NokiaN9,
	"nokialumia520":      devices.NokiaLumia520,
	"microsoftlumia550":  devices.MicrosoftLumia550,
	"microsoftlumia950":  devices.MicrosoftLumia950,
	"galaxys3":           devices.GalaxySIII,
	"galaxys5":           devices.GalaxyS5,
	"galaxynote3":        devices.GalaxyNote3,
	"galaxynote2":        devices.GalaxyNoteII,
	"galaxyfold":         devices.GalaxyFold,
	"jiophone2":          devices.JioPhone2,
	"kindlefirehdx":      devices.KindleFireHDX,
	"ipadmini":           devices.IPadMini,
	"ipad":               devices.IPad,
	"ipadpro":            devices.IPadPro,
	"blackberryplaybook": devices.BlackberryPlayBook,
	"motog4":             devices.MotoG4,
	"surfaceduo":         devices.SurfaceDuo,
	"laptoptouch":        devices.LaptopWithTouch,
	"laptophidpi":        devices.LaptopWithHiDPIScreen,
	"laptopmdpi":         devices.LaptopWithMDPIScreen,
}

func normalizeDevice(name string) string {
	r := strings.NewReplacer("-", "", "_", "", " ", "", ".", "")
	return r.Replace(strings.ToLower(name))
}

func deviceNames() []string {
	out := make([]string, 0, len(deviceList))
	for k := range deviceList {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// applyEmulation re-applies the stored device whenever a page is attached; a
// failure only warns, so a page that can't be emulated won't sink the command.
func applyEmulation(page *rod.Page, s *State) {
	if s == nil || s.Emulate == "" {
		return
	}
	device, ok := deviceList[s.Emulate]
	if !ok {
		return
	}
	if s.Landscape {
		device = device.Landscape()
	}
	if err := page.Emulate(device); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not emulate %s: %v\n", s.Emulate, err)
	}
}

func cmdEmulate(args []string) {
	s, err := loadState()
	if err != nil {
		fatal("%v", err)
	}

	landscape := false
	var positional []string
	for _, a := range args {
		switch a {
		case "--landscape", "-l":
			landscape = true
		default:
			if strings.HasPrefix(a, "-") {
				fatal("unknown flag: %s", a)
			}
			positional = append(positional, a)
		}
	}

	if len(positional) == 0 {
		if s.Emulate == "" {
			fmt.Println("no emulation (desktop)")
			return
		}
		mode := s.Emulate
		if s.Landscape {
			mode += " (landscape)"
		}
		fmt.Println(mode)
		return
	}

	name := normalizeDevice(positional[0])
	if name == "clear" || name == "off" || name == "desktop" || name == "none" {
		s.Emulate, s.Landscape = "", false
		if err := saveState(s); err != nil {
			fatal("%v", err)
		}
		// Clear the live page too, else the override lingers until a re-attach.
		if browser, err := connectBrowser(s); err == nil {
			if page, err := getActivePage(browser, s); err == nil {
				_ = page.Emulate(devices.Clear)
			}
		}
		fmt.Println("emulation cleared")
		return
	}

	if _, ok := deviceList[name]; !ok {
		fatal("unknown device %q\navailable: %s", positional[0], strings.Join(deviceNames(), ", "))
	}
	s.Emulate, s.Landscape = name, landscape
	if err := saveState(s); err != nil {
		fatal("%v", err)
	}

	// Attaching applies the device (see getActivePage), so the open page reflows
	// now without waiting for a reload.
	browser, err := connectBrowser(s)
	if err != nil {
		fatal("%v", err)
	}
	if _, err := getActivePage(browser, s); err != nil {
		fatal("%v", err)
	}

	device := deviceList[name]
	screen := device.Screen.Vertical
	if landscape {
		screen = device.Screen.Horizontal
	}
	fmt.Printf("emulating %s (%dx%d @%gx)\n", name, screen.Width, screen.Height, device.Screen.DevicePixelRatio)
}
