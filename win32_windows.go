package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// The Win32 calls golang.org/x/sys/windows has no wrapper for. There's no
// cgo here: they're loaded by name, the first time they're used.

var (
	kernel32                 = windows.NewLazySystemDLL("kernel32.dll")
	procGetSystemTimes       = kernel32.NewProc("GetSystemTimes")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
	procGetTickCount64       = kernel32.NewProc("GetTickCount64")
)

// fileTime100ns is a FILETIME as the 100-nanosecond count it is.
func fileTime100ns(f windows.Filetime) uint64 {
	return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime)
}

// systemTimes is the time all the processors together have spent idle, in the
// kernel (the idle time included) and in programs, in 100ns.
func systemTimes() (idle, kernel, user uint64, ok bool) {
	var i, k, u windows.Filetime
	r, _, _ := procGetSystemTimes.Call(uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	return fileTime100ns(i), fileTime100ns(k), fileTime100ns(u), r != 0
}

// processorPerformance is SYSTEM_PROCESSOR_PERFORMANCE_INFORMATION: a
// processor's times in 100ns. Kernel includes the idle time, the deferred
// procedure calls and the interrupts.
type processorPerformance struct {
	Idle, Kernel, User, DPC, Interrupt int64
	InterruptCount                     uint32
}

// processorTimes is each logical processor's times (of the processor group
// the program runs in: the first 64).
func processorTimes() []processorPerformance {
	buf := make([]processorPerformance, 256)
	var got uint32
	err := windows.NtQuerySystemInformation(windows.SystemProcessorPerformanceInformation, unsafe.Pointer(&buf[0]),
		uint32(len(buf))*uint32(unsafe.Sizeof(buf[0])), &got)
	if err != nil {
		return nil
	}
	return buf[:int(got)/int(unsafe.Sizeof(buf[0]))]
}

// memoryStatus is MEMORYSTATUSEX.
type memoryStatus struct {
	Length, MemoryLoad                                 uint32
	TotalPhys, AvailPhys, TotalPageFile, AvailPageFile uint64
	TotalVirtual, AvailVirtual, AvailExtendedVirtual   uint64
}

func memoryNow() (memoryStatus, bool) {
	m := memoryStatus{Length: uint32(unsafe.Sizeof(memoryStatus{}))}
	r, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m)))
	return m, r != 0
}

// sinceBoot is the milliseconds since the machine started.
func sinceBoot() uint64 {
	r, _, _ := procGetTickCount64.Call()
	return uint64(r)
}

// systemPagefileInformation is SYSTEM_PAGEFILE_INFORMATION's class for
// NtQuerySystemInformation: a record a page file, sizes in pages.
const systemPagefileInformation = 18

// pageFileUse is how much page file the system has in all and in use, in
// bytes: what Task Manager's commit figures leave out and WMI's
// Win32_PageFileUsage shows.
func pageFileUse() (total, inUse uint64, ok bool) {
	const header = 16 // NextEntryOffset, TotalSize, TotalInUse, PeakUsage: the rest is a name
	const page = 4096
	buf := make([]byte, 4096)
	for range 4 {
		var got uint32
		err := windows.NtQuerySystemInformation(systemPagefileInformation, unsafe.Pointer(&buf[0]), uint32(len(buf)), &got)
		if err == windows.STATUS_INFO_LENGTH_MISMATCH {
			buf = make([]byte, got+1024)
			continue
		}
		if err != nil || got < header {
			return 0, 0, false
		}
		for off := uint32(0); ; {
			rec := (*[4]uint32)(unsafe.Pointer(&buf[off]))
			total, inUse = total+uint64(rec[1])*page, inUse+uint64(rec[2])*page
			if rec[0] == 0 || off+rec[0]+header > uint32(len(buf)) {
				return total, inUse, true
			}
			off += rec[0]
		}
	}
	return 0, 0, false
}
