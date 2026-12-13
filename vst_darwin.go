//go:build !plugin

package vst2

/*
#include <dlfcn.h>
#include <stdlib.h>
#include <stdint.h>
#include <string.h>
#include <pthread.h>

// Resolve CoreFoundation at runtime so a host can also be cross-compiled
// with a Darwin libc toolchain. The module stays resident for all bundles.
static pthread_once_t cf_once = PTHREAD_ONCE_INIT;
static void *(*file_url)(void *,const uint8_t *,long,unsigned char);
static void *(*create_bundle)(void *,void *);
static void *(*create_string)(void *,const char *,uint32_t);
static void *(*function_named)(void *,void *);
static void *(*info_value)(void *,void *);
static unsigned char (*get_string)(void *,char *,long,uint32_t);
static void (*release_cf)(void *);
static void load_cf(void) {
    void *lib = dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation",RTLD_LAZY|RTLD_LOCAL);
    if (!lib) return;
    file_url = dlsym(lib,"CFURLCreateFromFileSystemRepresentation");
    create_bundle = dlsym(lib,"CFBundleCreate");
    create_string = dlsym(lib,"CFStringCreateWithCString");
    function_named = dlsym(lib,"CFBundleGetFunctionPointerForName");
    info_value = dlsym(lib,"CFBundleGetValueForInfoDictionaryKey");
    get_string = dlsym(lib,"CFStringGetCString");
    release_cf = dlsym(lib,"CFRelease");
}
static void *open_bundle(const char *path, const char *entry, uintptr_t *handle, char *name, long capacity) {
    pthread_once(&cf_once, load_cf);
    if (!file_url || !create_bundle || !create_string || !function_named || !release_cf) return NULL;
    void *url = file_url(NULL,(const uint8_t *)path,strlen(path),1);
    if (!url) return NULL;
    void *bundle = create_bundle(NULL,url);
    release_cf(url);
    if (!bundle) return NULL;
    const uint32_t utf8 = 0x08000100;
    void *key = create_string(NULL,entry,utf8);
    void *symbol = key ? function_named(bundle,key) : NULL;
    if (key) release_cf(key);
    if (!symbol) {
        release_cf(bundle);
        return NULL;
    }
    *handle = (uintptr_t)bundle;
    key = create_string(NULL,"CFBundleName",utf8);
    if (key) {
        // The info dictionary owns this value.
        void *value = info_value ? info_value(bundle,key) : NULL;
        if (!value || !get_string || !get_string(value,name,capacity,utf8)) name[0]=0;
        release_cf(key);
    }
    return symbol;
}
static void close_bundle(uintptr_t handle) { release_cf((void *)handle); }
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
