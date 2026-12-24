//go:build darwin

package macos

/*
#include <stdlib.h>
#include "bridge.h"
*/
import "C"
import "unsafe"

// SystemLanguage returns the user's preferred language tag from macOS
// (for example "de-DE" or "zh-Hans-CN").
func SystemLanguage() string {
	c := C.ruhzeit_system_language()
	if c == nil {
		return "en"
	}
	defer C.free(unsafe.Pointer(c))
	return C.GoString(c)
}
