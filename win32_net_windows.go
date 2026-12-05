package main

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The network interfaces' byte counts, from GetIfTable2.

var (
	iphlpapi         = windows.NewLazySystemDLL("iphlpapi.dll")
	procGetIfTable2  = iphlpapi.NewProc("GetIfTable2")
	procFreeMibTable = iphlpapi.NewProc("FreeMibTable")
)

// mibIfRow2 is MIB_IF_ROW2 (1352 bytes): Go lays it out as C does.
type mibIfRow2 struct {
	InterfaceLuid               uint64
	InterfaceIndex              uint32
	InterfaceGUID               windows.GUID
	Alias                       [257]uint16
	Description                 [257]uint16
	PhysicalAddressLength       uint32
	PhysicalAddress             [32]byte
	PermanentPhysicalAddress    [32]byte
	MTU                         uint32
	Type                        uint32
	TunnelType                  uint32
	MediaType                   uint32
	PhysicalMediumType          uint32
	AccessType                  uint32
	DirectionType               uint32
	InterfaceAndOperStatusFlags uint8 // bit 0 hardware, bit 1 filter
	OperStatus                  uint32
	AdminStatus                 uint32
	MediaConnectState           uint32
	NetworkGUID                 windows.GUID
	ConnectionType              uint32
	TransmitLinkSpeed           uint64
	ReceiveLinkSpeed            uint64
	InOctets, InUcastPkts       uint64
	InNUcastPkts, InDiscards    uint64
	InErrors, InUnknownProtos   uint64
	InUcastOctets               uint64
	InMulticastOctets           uint64
	InBroadcastOctets           uint64
	OutOctets, OutUcastPkts     uint64
	OutNUcastPkts, OutDiscards  uint64
	OutErrors                   uint64
	OutUcastOctets              uint64
	OutMulticastOctets          uint64
	OutBroadcastOctets          uint64
	OutQLen                     uint64
}

const (
	ifOperUp         = 1
	ifTypeLoopback   = 24
	tunnelTypeNone   = 0
	ifFlagHardware   = 1 << 0
	ifFlagFilter     = 1 << 1
	mibIfTableHeader = 8 // NumEntries, padded to the rows' alignment
)

// physicalInterface is an interface that's up on a real adapter: not
// loopback, a tunnel, a filter driver's copy of another or Hyper-V's virtual
// switch (WSL's included), whose traffic is counted on the adapter under them.
func physicalInterface(r *mibIfRow2, alias string) bool {
	return r.OperStatus == ifOperUp && r.Type != ifTypeLoopback && r.TunnelType == tunnelTypeNone &&
		r.InterfaceAndOperStatusFlags&ifFlagHardware != 0 && r.InterfaceAndOperStatusFlags&ifFlagFilter == 0 &&
		!strings.HasPrefix(strings.ToLower(alias), "vethernet")
}

// netdevLines is /proc/net/dev's lines for the physical interfaces: what
// parseLinux reads. The name is the interface's alias with no spaces, behind
// "nic-" so realInterface, made for Linux's names, takes it.
func netdevLines() []string {
	var table unsafe.Pointer
	if r, _, _ := procGetIfTable2.Call(uintptr(unsafe.Pointer(&table))); r != 0 || table == nil {
		return nil
	}
	defer procFreeMibTable.Call(uintptr(table))
	n := int(*(*uint32)(table))
	rows := unsafe.Slice((*mibIfRow2)(unsafe.Add(table, mibIfTableHeader)), n)
	var out []string
	for i := range rows {
		r := &rows[i]
		alias := windows.UTF16ToString(r.Alias[:])
		if !physicalInterface(r, alias) {
			continue
		}
		name := "nic-" + strings.Join(strings.Fields(strings.ReplaceAll(alias, ":", " ")), "-")
		out = append(out, fmt.Sprintf("%s: %d 0 0 0 0 0 0 0 %d 0 0 0 0 0 0 0", name, r.InOctets, r.OutOctets))
	}
	return out
}
