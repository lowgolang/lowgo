// Copyright 2026 The LowGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import "unsafe"

// sysAlloc transitions an OS-chosen region of memory from None to Ready.
// More specifically, it obtains a large chunk of zeroed memory from the
// operating system, typically on the order of a hundred kilobytes
// or a megabyte. This memory is always immediately available for use.
//
// Don't split the stack as this method may be invoked without a valid G, which
// prevents us from allocating more stack.
//
// sysStat must be non-nil.
//
//go:nosplit
func Mem_sysAlloc(n uintptr, sysStat *sysMemStat, vmaName string) unsafe.Pointer {
	return sysAlloc(n, sysStat, vmaName)
}

// Don't split the stack as this method may be invoked without a valid G, which
// prevents us from allocating more stack.
//
//go:nosplit
func Mem_sysAllocOS(n uintptr, vmaName string) unsafe.Pointer {
	return sysAllocOS(n, vmaName)
}

// sysUnused transitions a memory region from Ready to Prepared. It notifies the
// operating system that the physical pages backing this memory region are no
// longer needed and can be reused for other purposes. The contents of a
// sysUnused memory region are considered forfeit and the region must not be
// accessed again until sysUsed is called.
func Mem_sysUnused(v unsafe.Pointer, n uintptr) {
	sysUnused(v, n)
}

// sysUsed transitions a memory region from Prepared to Ready. It notifies the
// operating system that the memory region is needed and ensures that the region
// may be safely accessed. This is typically a no-op on systems that don't have
// an explicit commit step and hard over-commit limits, but is critical on
// Windows, for example.
//
// This operation is idempotent for memory already in the Prepared state, so
// it is safe to refer, with v and n, to a range of memory that includes both
// Prepared and Ready memory. However, the caller must provide the exact amount
// of Prepared memory for accounting purposes.
func Mem_sysUsed(v unsafe.Pointer, n, prepared uintptr) {
	sysUsed(v, n, prepared)
}

func Mem_sysUsedOS(v unsafe.Pointer, n uintptr) {
	sysUsedOS(v, n)
}

// sysHugePage does not transition memory regions, but instead provides a
// hint to the OS that it would be more efficient to back this memory region
// with pages of a larger size transparently.
func Mem_sysHugePage(v unsafe.Pointer, n uintptr) {
	sysHugePage(v, n)
}

// sysNoHugePage does not transition memory regions, but instead provides a
// hint to the OS that it would be less efficient to back this memory region
// with pages of a larger size transparently.
func Mem_sysNoHugePage(v unsafe.Pointer, n uintptr) {
	sysNoHugePage(v, n)
}

// sysHugePageCollapse attempts to immediately back the provided memory region
// with huge pages. It is best-effort and may fail silently.
func Mem_sysHugePageCollapse(v unsafe.Pointer, n uintptr) {
	sysHugePageCollapse(v, n)
}

// sysFree transitions a memory region from Ready to None. Therefore, it
// returns memory unconditionally.
//
// sysStat must be non-nil.
//
// The size and start address must exactly match the size and returned address
// from the original sysAlloc/sysReserve/sysReserveAligned call. That is,
// sysFree cannot be used to free a subset of a memory region.
//
// Don't split the stack as this function may be invoked without a valid G,
// which prevents us from allocating more stack.
//
//go:nosplit
func Mem_sysFree(v unsafe.Pointer, n uintptr, sysStat *sysMemStat) {
	sysFree(v, n, sysStat)
}

// Don't split the stack as this function may be invoked without a valid G,
// which prevents us from allocating more stack.
//
//go:nosplit
func Mem_sysFreeOS(v unsafe.Pointer, n uintptr) {
	sysFreeOS(v, n)
}

// sysFault transitions a memory region from Ready to Reserved. It
// marks a region such that it will always fault if accessed. Used only for
// debugging the runtime.
func Mem_sysFault(v unsafe.Pointer, n uintptr) {
	sysFault(v, n)
}

func Mem_sysFaultOS(v unsafe.Pointer, n uintptr) {
	sysFaultOS(v, n)
}

// sysReserve transitions a memory region from None to Reserved. It reserves
// address space in such a way that it would cause a fatal fault upon access
// (either via permissions or not committing the memory). Such a reservation is
// thus never backed by physical memory.
//
// If the pointer passed to it is non-nil, the caller wants the reservation
// there, but sysReserve can still choose another location if that one is
// unavailable.
//
// sysReserve returns OS-aligned memory. If a larger alignment is required, use
// sysReservedAligned.
func Mem_sysReserve(v unsafe.Pointer, n uintptr, vmaName string) unsafe.Pointer {
	return sysReserve(v, n, vmaName)
}

func Mem_sysReserveOS(v unsafe.Pointer, n uintptr, vmaName string) unsafe.Pointer {
	return sysReserveOS(v, n, vmaName)
}

// sysReserveAligned transitions a memory region from None to Reserved.
//
// Semantics are equivlent to sysReserve, but the returned pointer is aligned
// to align bytes. It may reserve either n or n+align bytes, so it returns the
// size that was reserved.
func Mem_sysReserveAligned(v unsafe.Pointer, size, align uintptr, vmaName string) (unsafe.Pointer, uintptr) {
	return sysReserveAligned(v, size, align, vmaName)
}

// sysUnreserve transitions a memory region from Reserved to None.
//
// The size and start address must exactly match the size and returned address
// from sysReserve/sysReserveAligned. That is, sysUnreserve cannot be used to
// unreserve a subset of a memory region.
//
// Don't split the stack as this function may be invoked without a valid G,
// which prevents us from allocating more stack.
//
//go:nosplit
func Mem_sysUnreserve(v unsafe.Pointer, n uintptr) {
	sysUnreserve(v, n)
}

// sysMap transitions a memory region from Reserved to Prepared. It ensures the
// memory region can be efficiently transitioned to Ready.
//
// sysStat must be non-nil.
func Mem_sysMap(v unsafe.Pointer, n uintptr, sysStat *sysMemStat, vmaName string) {
	sysMap(v, n, sysStat, vmaName)
}

func Mem_sysMapOS(v unsafe.Pointer, n uintptr, vmaName string) {
	sysMapOS(v, n, vmaName)
}

// needZeroAfterSysUnused reports whether memory returned by sysUnused must be
// zeroed for use.
func Mem_needZeroAfterSysUnused() bool {
	return needZeroAfterSysUnused()
}
