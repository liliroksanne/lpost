package services

import (
	"syscall"
	"unsafe"
)

var (
	kernel32       = syscall.NewLazyDLL("kernel32.dll")
	systemTimes    = kernel32.NewProc("GetSystemTimes")
	memoryStatus   = kernel32.NewProc("GlobalMemoryStatusEx")
	ipHelper       = syscall.NewLazyDLL("iphlpapi.dll")
	getInterfaces  = ipHelper.NewProc("GetIfTable2")
	freeInterfaces = ipHelper.NewProc("FreeMibTable")
)

type memoryStatusEx struct {
	size, load                                      uint32
	totalPhysical, availablePhysical                uint64
	totalPage, availablePage                        uint64
	totalVirtual, availableVirtual, extendedVirtual uint64
}

// MIB_IF_ROW2 layout from netioapi.h. Padding keeps the native eight-byte alignment.
type hostInterfaceRow struct {
	luid                                                uint64
	index                                               uint32
	guid                                                [16]byte
	alias, description                                  [257]uint16
	physicalLength                                      uint32
	physical, permanent                                 [32]byte
	mtu, kind, tunnel, media, medium, access, direction uint32
	flags                                               uint8
	_                                                   [3]byte
	oper, admin, mediaState                             uint32
	network                                             [16]byte
	connection                                          uint32
	txSpeed, rxSpeed                                    uint64
	received                                            uint64
	_                                                   [8]uint64
	sent                                                uint64
	_                                                   [8]uint64
}

type hostInterfaceTable struct {
	count uint32
	_     uint32
	first [1]hostInterfaceRow
}

func readHostReading() hostReading {
	var reading hostReading
	var idle, kernel, user syscall.Filetime
	ok, _, _ := systemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	if ok != 0 {
		ticks := func(ft syscall.Filetime) uint64 { return uint64(ft.HighDateTime)<<32 | uint64(ft.LowDateTime) }
		reading.idle, reading.total = ticks(idle), ticks(kernel)+ticks(user)
	}
	var mem memoryStatusEx
	mem.size = uint32(unsafe.Sizeof(mem))
	ok, _, _ = memoryStatus.Call(uintptr(unsafe.Pointer(&mem)))
	if ok != 0 && mem.totalPhysical >= mem.availablePhysical {
		reading.ramTotal, reading.ramUsed = mem.totalPhysical, mem.totalPhysical-mem.availablePhysical
	}

	var table *hostInterfaceTable
	status, _, _ := getInterfaces.Call(uintptr(unsafe.Pointer(&table)))
	if status == 0 && table != nil {
		defer freeInterfaces.Call(uintptr(unsafe.Pointer(table)))
		reading.network = make(map[uint64]hostNetworkCounters)
		for _, row := range unsafe.Slice(&table.first[0], table.count) {
			// Skip software loopback; include active adapter traffic, including VPNs.
			if row.kind != 24 && row.oper == 1 {
				reading.network[row.luid] = hostNetworkCounters{row.received, row.sent}
			}
		}
	}
	return reading
}
