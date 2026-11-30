//go:build darwin

package hardware

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation

#include <IOKit/hid/IOHIDManager.h>
#include <IOKit/hid/IOHIDKeys.h>
#include <CoreFoundation/CoreFoundation.h>
#include <pthread.h>
#include <stdlib.h>
#include <string.h>
#include <stdio.h>

#define MAX_HID_DEVICES 16
#define MAX_HID_AXES    16

typedef struct {
	IOHIDElementRef element;
	uint32_t usage;
	CFIndex logicalMin;
	CFIndex logicalMax;
	double normalized;
	char label[32];
} AxisSlot;

typedef struct {
	int inUse;
	IOHIDDeviceRef device;
	char id[128];
	char name[128];
	int axisCount;
	AxisSlot axes[MAX_HID_AXES];
} HIDDeviceState;

static pthread_mutex_t g_hid_mutex = PTHREAD_MUTEX_INITIALIZER;
static HIDDeviceState g_devices[MAX_HID_DEVICES];
static IOHIDManagerRef g_manager = NULL;
static CFRunLoopRef g_runloop = NULL;

static const char* usage_label(uint32_t usage) {
	switch (usage) {
		case kHIDUsage_GD_X:      return "X";
		case kHIDUsage_GD_Y:      return "Y";
		case kHIDUsage_GD_Z:      return "Z";
		case kHIDUsage_GD_Rx:     return "Rx";
		case kHIDUsage_GD_Ry:     return "Ry";
		case kHIDUsage_GD_Rz:     return "Rz";
		case kHIDUsage_GD_Slider: return "Slider";
		case kHIDUsage_GD_Dial:   return "Dial";
		case kHIDUsage_GD_Wheel:  return "Wheel";
		default:                  return "Asse";
	}
}

static void cfstring_to_cstr(CFStringRef ref, char *buf, size_t bufLen) {
	if (!ref || !CFStringGetCString(ref, buf, (CFIndex)bufLen, kCFStringEncodingUTF8)) {
		buf[0] = '\0';
	}
}

static double normalize_value(CFIndex val, CFIndex lmin, CFIndex lmax) {
	if (lmax <= lmin) {
		return 0.0;
	}
	double norm = 2.0 * ((double)(val - lmin) / (double)(lmax - lmin)) - 1.0;
	if (norm > 1.0) norm = 1.0;
	if (norm < -1.0) norm = -1.0;
	return norm;
}

static int compare_axes_by_usage(const void *a, const void *b) {
	const AxisSlot *sa = (const AxisSlot *)a;
	const AxisSlot *sb = (const AxisSlot *)b;
	if (sa->usage < sb->usage) return -1;
	if (sa->usage > sb->usage) return 1;
	return 0;
}

static void on_device_matched(void *ctx, IOReturn res, void *sender, IOHIDDeviceRef dev) {
	(void)ctx; (void)res; (void)sender;
	pthread_mutex_lock(&g_hid_mutex);

	int slotIdx = -1;
	for (int i = 0; i < MAX_HID_DEVICES; i++) {
		if (g_devices[i].inUse && g_devices[i].device == dev) {
			pthread_mutex_unlock(&g_hid_mutex);
			return;
		}
		if (!g_devices[i].inUse && slotIdx == -1) {
			slotIdx = i;
		}
	}
	if (slotIdx == -1) {
		pthread_mutex_unlock(&g_hid_mutex);
		return;
	}

	HIDDeviceState *st = &g_devices[slotIdx];
	memset(st, 0, sizeof(*st));
	st->inUse = 1;
	st->device = dev;

	CFStringRef prodRef = (CFStringRef)IOHIDDeviceGetProperty(dev, CFSTR(kIOHIDProductKey));
	cfstring_to_cstr(prodRef, st->name, sizeof(st->name));
	if (st->name[0] == '\0') {
		snprintf(st->name, sizeof(st->name), "Controller USB #%d", slotIdx + 1);
	}

	int vid = 0, pid = 0, loc = 0;
	CFNumberRef vidRef = (CFNumberRef)IOHIDDeviceGetProperty(dev, CFSTR(kIOHIDVendorIDKey));
	CFNumberRef pidRef = (CFNumberRef)IOHIDDeviceGetProperty(dev, CFSTR(kIOHIDProductIDKey));
	CFNumberRef locRef = (CFNumberRef)IOHIDDeviceGetProperty(dev, CFSTR(kIOHIDLocationIDKey));
	if (vidRef) CFNumberGetValue(vidRef, kCFNumberIntType, &vid);
	if (pidRef) CFNumberGetValue(pidRef, kCFNumberIntType, &pid);
	if (locRef) CFNumberGetValue(locRef, kCFNumberIntType, &loc);
	snprintf(st->id, sizeof(st->id), "%04x:%04x:%08x", vid, pid, loc);

	CFArrayRef elements = IOHIDDeviceCopyMatchingElements(dev, NULL, kIOHIDOptionsTypeNone);
	if (elements) {
		CFIndex count = CFArrayGetCount(elements);
		for (CFIndex i = 0; i < count && st->axisCount < MAX_HID_AXES; i++) {
			IOHIDElementRef elem = (IOHIDElementRef)CFArrayGetValueAtIndex(elements, i);
			IOHIDElementType etype = IOHIDElementGetType(elem);
			if (etype != kIOHIDElementTypeInput_Axis && etype != kIOHIDElementTypeInput_Misc) {
				continue;
			}
			uint32_t page = IOHIDElementGetUsagePage(elem);
			uint32_t usage = IOHIDElementGetUsage(elem);
			if (page != kHIDPage_GenericDesktop || usage < kHIDUsage_GD_X || usage > kHIDUsage_GD_Wheel) {
				continue;
			}
			CFIndex lmin = IOHIDElementGetLogicalMin(elem);
			CFIndex lmax = IOHIDElementGetLogicalMax(elem);
			if (lmax <= lmin) {
				continue;
			}
			// Evita duplicati sulla stessa usage
			int dup = 0;
			for (int a = 0; a < st->axisCount; a++) {
				if (st->axes[a].usage == usage) {
					dup = 1;
					break;
				}
			}
			if (dup) continue;

			AxisSlot *ax = &st->axes[st->axisCount];
			ax->element = elem;
			ax->usage = usage;
			ax->logicalMin = lmin;
			ax->logicalMax = lmax;
			ax->normalized = 0.0;
			snprintf(ax->label, sizeof(ax->label), "%s", usage_label(usage));
			st->axisCount++;
		}
		qsort(st->axes, (size_t)st->axisCount, sizeof(AxisSlot), compare_axes_by_usage);
		CFRelease(elements);
	}

	pthread_mutex_unlock(&g_hid_mutex);
}

static void on_device_removed(void *ctx, IOReturn res, void *sender, IOHIDDeviceRef dev) {
	(void)ctx; (void)res; (void)sender;
	pthread_mutex_lock(&g_hid_mutex);
	for (int i = 0; i < MAX_HID_DEVICES; i++) {
		if (g_devices[i].inUse && g_devices[i].device == dev) {
			memset(&g_devices[i], 0, sizeof(g_devices[i]));
			break;
		}
	}
	pthread_mutex_unlock(&g_hid_mutex);
}

static void on_input_value(void *ctx, IOReturn res, void *sender, IOHIDValueRef value) {
	(void)ctx; (void)res; (void)sender;
	IOHIDElementRef elem = IOHIDValueGetElement(value);
	IOHIDDeviceRef dev = IOHIDElementGetDevice(elem);
	CFIndex intVal = IOHIDValueGetIntegerValue(value);

	pthread_mutex_lock(&g_hid_mutex);
	for (int i = 0; i < MAX_HID_DEVICES; i++) {
		if (!g_devices[i].inUse || g_devices[i].device != dev) continue;
		for (int a = 0; a < g_devices[i].axisCount; a++) {
			if (g_devices[i].axes[a].element == elem) {
				g_devices[i].axes[a].normalized = normalize_value(
					intVal,
					g_devices[i].axes[a].logicalMin,
					g_devices[i].axes[a].logicalMax
				);
				break;
			}
		}
		break;
	}
	pthread_mutex_unlock(&g_hid_mutex);
}

static CFDictionaryRef create_usage_dict(uint32_t page, uint32_t usage) {
	CFStringRef keys[2] = { CFSTR(kIOHIDDeviceUsagePageKey), CFSTR(kIOHIDDeviceUsageKey) };
	CFNumberRef pNum = CFNumberCreate(kCFAllocatorDefault, kCFNumberIntType, &page);
	CFNumberRef uNum = CFNumberCreate(kCFAllocatorDefault, kCFNumberIntType, &usage);
	CFTypeRef vals[2] = { pNum, uNum };
	CFDictionaryRef dict = CFDictionaryCreate(
		kCFAllocatorDefault,
		(const void **)keys,
		(const void **)vals,
		2,
		&kCFTypeDictionaryKeyCallBacks,
		&kCFTypeDictionaryValueCallBacks
	);
	CFRelease(pNum);
	CFRelease(uNum);
	return dict;
}

static int hid_init_and_run_loop(void) {
	g_manager = IOHIDManagerCreate(kCFAllocatorDefault, kIOHIDOptionsTypeNone);
	if (!g_manager) return -1;

	CFDictionaryRef m1 = create_usage_dict(kHIDPage_GenericDesktop, kHIDUsage_GD_Joystick);
	CFDictionaryRef m2 = create_usage_dict(kHIDPage_GenericDesktop, kHIDUsage_GD_GamePad);
	CFDictionaryRef m3 = create_usage_dict(kHIDPage_GenericDesktop, kHIDUsage_GD_MultiAxisController);
	CFTypeRef arrVals[3] = { m1, m2, m3 };
	CFArrayRef matchArr = CFArrayCreate(kCFAllocatorDefault, arrVals, 3, &kCFTypeArrayCallBacks);
	IOHIDManagerSetDeviceMatchingMultiple(g_manager, matchArr);
	CFRelease(matchArr);
	CFRelease(m1);
	CFRelease(m2);
	CFRelease(m3);

	IOHIDManagerRegisterDeviceMatchingCallback(g_manager, on_device_matched, NULL);
	IOHIDManagerRegisterDeviceRemovalCallback(g_manager, on_device_removed, NULL);
	IOHIDManagerRegisterInputValueCallback(g_manager, on_input_value, NULL);

	g_runloop = CFRunLoopGetCurrent();
	IOHIDManagerScheduleWithRunLoop(g_manager, g_runloop, kCFRunLoopDefaultMode);
	if (IOHIDManagerOpen(g_manager, kIOHIDOptionsTypeNone) != kIOReturnSuccess) {
		return -2;
	}
	return 0;
}

static void hid_run_once(void) {
	CFRunLoopRunInMode(kCFRunLoopDefaultMode, 0.015, false);
}

static void hid_stop(void) {
	if (g_manager) {
		if (g_runloop) {
			IOHIDManagerUnscheduleFromRunLoop(g_manager, g_runloop, kCFRunLoopDefaultMode);
		}
		IOHIDManagerClose(g_manager, kIOHIDOptionsTypeNone);
		CFRelease(g_manager);
		g_manager = NULL;
	}
}

static int hid_list_count(void) {
	pthread_mutex_lock(&g_hid_mutex);
	int c = 0;
	for (int i = 0; i < MAX_HID_DEVICES; i++) {
		if (g_devices[i].inUse) c++;
	}
	pthread_mutex_unlock(&g_hid_mutex);
	return c;
}

static int hid_get_device_info(int targetIdx, char *idOut, int idLen, char *nameOut, int nameLen, int *axisCountOut) {
	pthread_mutex_lock(&g_hid_mutex);
	int seen = 0;
	for (int i = 0; i < MAX_HID_DEVICES; i++) {
		if (!g_devices[i].inUse) continue;
		if (seen == targetIdx) {
			snprintf(idOut, (size_t)idLen, "%s", g_devices[i].id);
			snprintf(nameOut, (size_t)nameLen, "%s", g_devices[i].name);
			*axisCountOut = g_devices[i].axisCount;
			pthread_mutex_unlock(&g_hid_mutex);
			return 1;
		}
		seen++;
	}
	pthread_mutex_unlock(&g_hid_mutex);
	return 0;
}

static int hid_read_selected(const char *targetID, double *axesOut, int maxAxes, int *axisCountOut) {
	pthread_mutex_lock(&g_hid_mutex);
	for (int i = 0; i < MAX_HID_DEVICES; i++) {
		if (!g_devices[i].inUse) continue;
		if (strcmp(g_devices[i].id, targetID) == 0) {
			int n = g_devices[i].axisCount;
			if (n > maxAxes) n = maxAxes;
			for (int a = 0; a < n; a++) {
				axesOut[a] = g_devices[i].axes[a].normalized;
			}
			*axisCountOut = n;
			pthread_mutex_unlock(&g_hid_mutex);
			return 1;
		}
	}
	pthread_mutex_unlock(&g_hid_mutex);
	return 0;
}

static int hid_get_axis_labels(const char *targetID, char *labelsOut, int maxLen) {
	pthread_mutex_lock(&g_hid_mutex);
	labelsOut[0] = '\0';
	for (int i = 0; i < MAX_HID_DEVICES; i++) {
		if (!g_devices[i].inUse) continue;
		if (strcmp(g_devices[i].id, targetID) == 0) {
			int pos = 0;
			for (int a = 0; a < g_devices[i].axisCount; a++) {
				int w = snprintf(labelsOut + pos, (size_t)(maxLen - pos), "%s%s", (a > 0 ? "|" : ""), g_devices[i].axes[a].label);
				if (w < 0 || pos + w >= maxLen) break;
				pos += w;
			}
			pthread_mutex_unlock(&g_hid_mutex);
			return 1;
		}
	}
	pthread_mutex_unlock(&g_hid_mutex);
	return 0;
}
*/
import "C"

import (
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"aliante-rc/go-app/internal/flight"
)

// MacOSJoystickProvider legge joystick USB e gamepad PlayStation tramite IOKit HID su macOS.
type MacOSJoystickProvider struct {
	mu         sync.Mutex
	selectedID string
	stopCh     chan struct{}
	started    bool
}

// NewJoystickProvider avvia il listener IOKit HID su macOS.
func NewJoystickProvider() (*MacOSJoystickProvider, error) {
	p := &MacOSJoystickProvider{
		stopCh: make(chan struct{}),
	}
	ready := make(chan int, 1)

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		rc := int(C.hid_init_and_run_loop())
		ready <- rc
		if rc != 0 {
			return
		}
		defer C.hid_stop()

		for {
			select {
			case <-p.stopCh:
				return
			default:
				C.hid_run_once()
			}
		}
	}()

	if rc := <-ready; rc != 0 {
		// Non blocca l'avvio se IOKit HID non è inizializzabile (es. ambiente headless).
		return p, nil
	}
	p.started = true
	return p, nil
}

// Close arresta il loop HID in background.
func (p *MacOSJoystickProvider) Close() {
	p.mu.Lock()
	if p.started {
		close(p.stopCh)
		p.started = false
	}
	p.mu.Unlock()
}

// ListDevices elenca tutti i joystick e gamepad attualmente connessi.
func (p *MacOSJoystickProvider) ListDevices() ([]flight.ControllerDevice, error) {
	count := int(C.hid_list_count())
	devices := make([]flight.ControllerDevice, 0, count)

	idBuf := make([]byte, 128)
	nameBuf := make([]byte, 128)
	var axisCount C.int

	for i := 0; i < count; i++ {
		ok := C.hid_get_device_info(
			C.int(i),
			(*C.char)(unsafe.Pointer(&idBuf[0])), C.int(len(idBuf)),
			(*C.char)(unsafe.Pointer(&nameBuf[0])), C.int(len(nameBuf)),
			&axisCount,
		)
		if ok == 1 {
			devices = append(devices, flight.ControllerDevice{
				ID:        cString(idBuf),
				Name:      cString(nameBuf),
				AxisCount: int(axisCount),
			})
		}
	}
	return devices, nil
}

// SelectDevice imposta l'ID del controller attivo da leggere.
func (p *MacOSJoystickProvider) SelectDevice(id string) error {
	p.mu.Lock()
	p.selectedID = id
	p.mu.Unlock()
	return nil
}

// AxisLabels restituisce i nomi leggibili degli assi del dispositivo selezionato (es. ["X", "Y", "Z", "Rz"]).
func (p *MacOSJoystickProvider) AxisLabels(deviceID string) []string {
	if deviceID == "" {
		return nil
	}
	cID := C.CString(deviceID)
	defer C.free(unsafe.Pointer(cID))

	buf := make([]byte, 512)
	if C.hid_get_axis_labels(cID, (*C.char)(unsafe.Pointer(&buf[0])), C.int(len(buf))) != 1 {
		return nil
	}
	raw := cString(buf)
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "|")
}

// ReadSnapshot legge lo stato corrente del controller selezionato.
func (p *MacOSJoystickProvider) ReadSnapshot() flight.ControllerSnapshot {
	p.mu.Lock()
	targetID := p.selectedID
	p.mu.Unlock()

	if targetID == "" {
		return flight.ControllerSnapshot{Connected: false}
	}

	cID := C.CString(targetID)
	defer C.free(unsafe.Pointer(cID))

	var axesBuf [16]C.double
	var count C.int
	if C.hid_read_selected(cID, &axesBuf[0], C.int(len(axesBuf)), &count) != 1 {
		return flight.ControllerSnapshot{Connected: false, DeviceID: targetID}
	}

	axes := make([]float64, int(count))
	for i := 0; i < int(count); i++ {
		axes[i] = float64(axesBuf[i])
	}
	return flight.ControllerSnapshot{
		Connected: true,
		DeviceID:  targetID,
		Axes:      axes,
	}
}

func cString(b []byte) string {
	for i, ch := range b {
		if ch == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}
