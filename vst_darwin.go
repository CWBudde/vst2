//go:build !plugin

package vst2

/*
#cgo LDFLAGS: -framework CoreFoundation
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>
#include <string.h>

static void *open_bundle(const char *path, const char *entry, uintptr_t *handle, char *name, long capacity) {
    CFURLRef url = CFURLCreateFromFileSystemRepresentation(NULL,(const UInt8 *)path,strlen(path),true);
    if (!url) return NULL;
    CFBundleRef bundle = CFBundleCreate(NULL,url);
    CFRelease(url);
    if (!bundle) return NULL;
    CFStringRef key = CFStringCreateWithCString(NULL,entry,kCFStringEncodingUTF8);
    void *symbol = key ? CFBundleGetFunctionPointerForName(bundle,key) : NULL;
    if (key) CFRelease(key);
    if (!symbol) {
        CFRelease(bundle);
        return NULL;
    }
    *handle = (uintptr_t)bundle;
    // The info dictionary owns this value.
    CFTypeRef value = CFBundleGetValueForInfoDictionaryKey(bundle,kCFBundleNameKey);
    if (value && CFGetTypeID(value)==CFStringGetTypeID() &&
        !CFStringGetCString((CFStringRef)value,name,capacity,kCFStringEncodingUTF8)) name[0]=0;
    return symbol;
}
static void close_bundle(uintptr_t handle) { CFRelease((CFBundleRef)handle); }
*/
import "C"

import (
	"fmt"
	"path/filepath"
	"strings"
	"unsafe"
)

const FileExtension = ".vst"

var scanPaths = []string{
	"~/Library/Audio/Plug-Ins/VST",
	"/Library/Audio/Plug-Ins/VST",
}

// Open resolves VSTPluginMain in a macOS effect bundle.
func Open(path string) (*VST, error) {
	if path == "" || strings.IndexByte(path, 0) >= 0 {
		return nil, fmt.Errorf("invalid VST bundle path %q", path)
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	file, entry := C.CString(path), C.CString(main)
	defer C.free(unsafe.Pointer(file))
	defer C.free(unsafe.Pointer(entry))
	var name [1024]C.char
	var handle C.uintptr_t
	ep := C.open_bundle(file, entry, &handle, &name[0], C.long(len(name)))
	if ep == nil {
		return nil, fmt.Errorf("cannot load %s from VST bundle %q", main, path)
	}
	title := C.GoString(&name[0])
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(path), FileExtension)
	}
	return &VST{main: pluginMain(ep), handle: uintptr(handle), Name: title}, nil
}

// Close releases this host's reference to the shared bundle.
func (v *VST) Close() error {
	if v.handle != 0 {
		C.close_bundle(C.uintptr_t(v.handle))
		v.handle = 0
		v.main = nil
	}
	return nil
}
