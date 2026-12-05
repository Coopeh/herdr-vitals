package main

import (
	"fmt"
	"strconv"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The disks: how much each fixed drive has free, and what each physical
// disk has read and written.

// ioctlDiskPerformance is IOCTL_DISK_PERFORMANCE.
const ioctlDiskPerformance = 0x70020

// diskPerformance is DISK_PERFORMANCE.
type diskPerformance struct {
	BytesRead, BytesWritten, ReadTime, WriteTime, IdleTime int64
	ReadCount, WriteCount, QueueDepth, SplitCount          uint32
	QueryTime                                              int64
	StorageDeviceNumber                                    uint32
	StorageManagerName                                     [8]uint16
}

// diskstatsLines is /proc/diskstats' lines for the physical disks, read from
// \\.\PhysicalDriveN. The name is sda, sdb…: what wholeDisk takes for a
// disk, where "PhysicalDrive0" ends in a digit, as a partition's name does.
// None if the disks can't be asked (a program without administrator rights
// may not): then there's no disk activity, and the rest is as it was.
func diskstatsLines() []string {
	var out []string
	for n := 0; n < 26; n++ {
		path, _ := windows.UTF16PtrFromString(`\\.\PhysicalDrive` + strconv.Itoa(n))
		h, err := windows.CreateFile(path, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
		if err != nil {
			continue // not there (a removed disk leaves a gap in the numbers) or not ours to ask
		}
		var p diskPerformance
		var got uint32
		err = windows.DeviceIoControl(h, ioctlDiskPerformance, nil, 0, (*byte)(unsafe.Pointer(&p)), uint32(unsafe.Sizeof(p)), &got, nil)
		windows.CloseHandle(h)
		if err != nil {
			continue
		}
		// Linux's fields: reads, merged, sectors read, ms reading, writes,
		// merged, sectors written, then the rest.
		out = append(out, fmt.Sprintf("8 %d sd%c %d 0 %d 0 %d 0 %d 0 0 0 0", n*16, 'a'+n,
			p.ReadCount, p.BytesRead/512, p.WriteCount, p.BytesWritten/512))
	}
	return out
}

// dfLines is df -kP's lines for the fixed drives, as parseDF reads them: the
// drive ("C:") is the device and the mount.
func dfLines() []string {
	buf := make([]uint16, 512)
	n, err := windows.GetLogicalDriveStrings(uint32(len(buf)), &buf[0])
	if err != nil || int(n) > len(buf) {
		return nil
	}
	out := []string{"Filesystem 1024-blocks Used Available Capacity Mounted on"}
	for _, root := range splitNUL(buf[:n]) {
		rootPtr, _ := windows.UTF16PtrFromString(root)
		if windows.GetDriveType(rootPtr) != windows.DRIVE_FIXED {
			continue
		}
		var avail, total, free uint64
		if windows.GetDiskFreeSpaceEx(rootPtr, &avail, &total, &free) != nil {
			continue
		}
		drive := root[:len(root)-1] // "C:\" is "C:"
		out = append(out, fmt.Sprintf("%s %d %d %d - %s", drive, total/1024, (total-free)/1024, avail/1024, drive))
	}
	return out
}

// splitNUL splits a list of strings that each end in a NUL, as
// GetLogicalDriveStrings gives them.
func splitNUL(buf []uint16) []string {
	var out []string
	start := 0
	for i, c := range buf {
		if c == 0 {
			if i > start {
				out = append(out, windows.UTF16ToString(buf[start:i]))
			}
			start = i + 1
		}
	}
	return out
}
