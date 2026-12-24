//go:build darwin

package macos

/*
#include "bridge.h"
*/
import "C"

// SystemLanguage returns the user's preferred language as a short code.
func SystemLanguage() string {
	if C.ruhzeit_system_language_code() == 2 {
		return "de"
	}
	return "en"
}
