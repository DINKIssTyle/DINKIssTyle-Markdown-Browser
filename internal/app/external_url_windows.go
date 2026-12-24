package app

import (
	"fmt"
	"net/url"

	"golang.org/x/sys/windows"
)

func openDesktopURL(target string) error {
	// ShellExecute also accepts local executables. Only pass external link schemes.
	link, err := url.Parse(target)
	if err != nil {
		return err
	}
	switch link.Scheme {
	case "http", "https", "mailto":
	default:
		return fmt.Errorf("unsupported external URL scheme: %q", link.Scheme)
	}
	uri, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), uri, nil, nil, windows.SW_SHOWNORMAL)
}
