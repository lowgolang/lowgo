// Copyright 2026 The LowGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/abi"
	"unsafe"
)

// mcall switches from the g to the g0 stack and invokes fn(g),
// where g is the goroutine that made the call.
// mcall saves g's current PC/SP in g->sched so that it can be restored later.
// It is up to fn to arrange for that later execution, typically by recording
// g in a data structure, causing something to call ready(g) later.
// mcall returns to the original goroutine g later, when g has been rescheduled.
// fn must not return at all; typically it ends by calling schedule, to let the m
// run other goroutines.
//
// mcall can only be called from g stacks (not g0, not gsignal).
//
// This must NOT be go:noescape: if fn is a stack-allocated closure,
// fn puts g on a run queue, and g executes before fn returns, the
// closure will be invalidated while it is still executing.
func Stubs_mcall(fn func(*g)) {
	mcall(fn)
}

// systemstack runs fn on a system stack.
// If systemstack is called from the per-OS-thread (g0) stack, or
// if systemstack is called from the signal handling (gsignal) stack,
// systemstack calls fn directly and returns.
// Otherwise, systemstack is being called from the limited stack
// of an ordinary goroutine. In this case, systemstack switches
// to the per-OS-thread stack, calls fn, and switches back.
// It is common to use a func Stubs_literal as the argument, in order
// to share inputs and outputs with the code around the call
// to system stack:
//
//	... set up y ...
//	systemstack(func() {
//		x = bigcall(y)
//	})
//	... use x ...
//
//go:noescape
func Stubs_systemstack(fn func()) {
	systemstack(fn)
}

// in internal/bytealg/equal_*.s
//
//go:noescape
func Stubs_memequal(a, b unsafe.Pointer, size uintptr) bool {
	return memequal(a, b, size)
}

// noescape hides a pointer from escape analysis.  noescape is
// the identity function but escape analysis doesn't think the
// output depends on the input.  noescape is inlined and currently
// compiles down to zero instructions.
// USE CAREFULLY!
//
//go:nosplit
func Stubs_noescape(p unsafe.Pointer) unsafe.Pointer {
	return noescape(p)
}

// noEscapePtr hides a pointer from escape analysis. See noescape.
// USE CAREFULLY!
//
//go:nosplit
func Stubs_noEscapePtr[T any](p *T) *T {
	return noEscapePtr(p)
}

// Not all cgocallback frames are actually cgocallback,
// so not all have these arguments. Mark them uintptr so that the GC
// does not misinterpret memory when the arguments are not present.
// cgocallback is not called from Go, only from crosscall2 in runtime/cgo.
// This in turn calls cgocallbackg, which is where we'll find
// pointer-declared arguments.
//
// When fn is nil (frame is saved g), call dropm instead,
// this is used when the C thread is exiting.
func Stubs_cgocallback(fn, frame, ctxt uintptr) {
	cgocallback(fn, frame, ctxt)
}

// Undocumented stub.
func Stubs_gogo(buf *gobuf) {
	gogo(buf)
}

func Stubs_setg(gg *g) {
	setg(gg)
}

// reflectcall calls fn with arguments described by stackArgs, stackArgsSize,
// frameSize, and regArgs.
//
// Arguments passed on the stack and space for return values passed on the stack
// must be laid out at the space pointed to by stackArgs (with total length
// stackArgsSize) according to the ABI.
//
// stackRetOffset must be some value <= stackArgsSize that indicates the
// offset within stackArgs where the return value space begins.
//
// frameSize is the total size of the argument frame at stackArgs and must
// therefore be >= stackArgsSize. It must include additional space for spilling
// register arguments for stack growth and preemption.
//
// TODO(mknyszek): Once we don't need the additional spill space, remove frameSize,
// since frameSize will be redundant with stackArgsSize.
//
// Arguments passed in registers must be laid out in regArgs according to the ABI.
// regArgs will hold any return values passed in registers after the call.
//
// reflectcall copies stack arguments from stackArgs to the goroutine stack, and
// then copies back stackArgsSize-stackRetOffset bytes back to the return space
// in stackArgs once fn has completed. It also "unspills" argument registers from
// regArgs before calling fn, and spills them back into regArgs immediately
// following the call to fn. If there are results being returned on the stack,
// the caller should pass the argument frame type as stackArgsType so that
// reflectcall can execute appropriate write barriers during the copy.
//
// reflectcall expects regArgs.ReturnIsPtr to be populated indicating which
// registers on the return path will contain Go pointers. It will then store
// these pointers in regArgs.Ptrs such that they are visible to the GC.
//
// Package reflect passes a frame type. In package runtime, there is only
// one call that copies results back, in callbackWrap in syscall_windows.go, and it
// does NOT pass a frame type, meaning there are no write barriers invoked. See that
// call site for justification.
//
// Package reflect accesses this symbol through a linkname.
//
// Arguments passed through to reflectcall do not escape. The type is used
// only in a very limited callee of reflectcall, the stackArgs are copied, and
// regArgs is only used in the reflectcall frame.
//
//go:noescape
func Stubs_reflectcall(stackArgsType *_type, fn, stackArgs unsafe.Pointer, stackArgsSize, stackRetOffset, frameSize uint32, regArgs *abi.RegArgs) {
	reflectcall(stackArgsType, fn, stackArgs, stackArgsSize, stackRetOffset, frameSize, regArgs)
}

//go:nosplit
func Stubs_procyield(cycles uint32) {
	procyield(cycles)
}

// procyieldAsm is the assembly implementation of procyield.
func Stubs_procyieldAsm(cycles uint32) {
	procyieldAsm(cycles)
}

// goexit is the return stub at the top of every goroutine call stack.
// Each goroutine stack is constructed as if goexit called the
// goroutine's entry point function, so that when the entry point
// function returns, it will return to goexit, which will call goexit1
// to perform the actual exit.
//
// This function must* never be called directly. Call goexit1 instead.
// gentraceback assumes that goexit terminates the stack. A direct
// call on the stack will cause gentraceback to stop walking the stack
// prematurely and if there is leftover state it may panic.
//
// *, according to the Go developers who won't tell you what to do,
func Stubs_goexit() {
	goexit(neverCallThisFunction{})
}

// publicationBarrier performs a store/store barrier (a "publication"
// or "export" barrier). Some form of synchronization is required
// between initializing an object and making that object accessible to
// another processor. Without synchronization, the initialization
// writes and the "publication" write may be reordered, allowing the
// other processor to follow the pointer and observe an uninitialized
// object. In general, higher-level synchronization should be used,
// such as locking or an atomic pointer write. publicationBarrier is
// for when those aren't an option, such as in the implementation of
// the memory manager.
//
// There's no corresponding barrier for the read side because the read
// side naturally has a data dependency order. All architectures that
// Go supports or seems likely to ever support automatically enforce
// data dependency ordering.
func Stubs_publicationBarrier() {
	publicationBarrier()
}

// vzeroupper emits a VZEROUPPER instruction on amd64. It is a compiler
// intrinsic and must only be called when cpu.X86.HasAVX is true.
//
//go:nosplit
func Stubs_vzeroupper() {
	vzeroupper()
}

//go:noescape
func Stubs_asmcgocall(fn, arg unsafe.Pointer) int32 {
	return asmcgocall(fn, arg)
}

func Stubs_morestack() {
	morestack()
}

func Stubs_morestack_noctxt() {
	morestack_noctxt()
}

func Stubs_rt0_go() {
	rt0_go()
}

func Stubs_rt0_lib_go() {
	rt0_lib_go()
}

func Stubs_systemstack_switch() {
	systemstack_switch()
}

// alignDown rounds n down to a multiple of a. a must be a power of 2.
//
//go:nosplit
func Stubs_alignDown(n, a uintptr) uintptr {
	return alignDown(n, a)
}

// divRoundUp returns ceil(n / a).
//
//go:nosplit
func Stubs_divRoundUp(n, a uintptr) uintptr {
	return divRoundUp(n, a)
}

func Stubs_memequal_varlen(a, b unsafe.Pointer) bool {
	return memequal_varlen(a, b)
}

// bool2int returns 0 if x is false or 1 if x is true.
func Stubs_bool2int(x bool) int {
	return bool2int(x)
}

// abort crashes the runtime in situations where even throw might not
// work. In general it should do something a debugger will recognize
// (e.g., an INT3 on x86). A crash in abort is recognized by the
// signal handler, which will attempt to tear down the runtime
// immediately.
func Stubs_abort() {
	abort()
}

// Called from compiled code; declared for vet; do NOT call from Go (or do).
func Stubs_gcWriteBarrier1() {
	gcWriteBarrier1()
}

func Stubs_gcWriteBarrier2() {
	gcWriteBarrier2()
}
func Stubs_gcWriteBarrier3() {
	gcWriteBarrier3()
}
func Stubs_gcWriteBarrier4() {
	gcWriteBarrier4()
}
func Stubs_gcWriteBarrier5() {
	gcWriteBarrier5()
}
func Stubs_gcWriteBarrier6() {
	gcWriteBarrier6()
}
func Stubs_gcWriteBarrier7() {
	gcWriteBarrier7()
}
func Stubs_gcWriteBarrier8() {
	gcWriteBarrier8()
}

func Stubs_duffzero() {
	duffzero()
}

func Stubs_duffcopy() {
	duffcopy()
}

// Called from linker-generated .initarray; declared for go vet; do NOT call from Go (or do, lol).
func Stubs_addmoduledata() {
	addmoduledata()
}

// Injected by the signal handler for panicking signals.
// Initializes any registers that have fixed meaning at calls but
// are scratch in bodies and calls sigpanic.
// On many platforms it just jumps to sigpanic.
func Stubs_sigpanic0() {
	sigpanic0()
}

// intArgRegs is used by the various register assignment
// algorithm implementations in the runtime. These include:.
// - Finalizers (mfinal.go)
// - Windows callbacks (syscall_windows.go)
//
// Both are stripped-down versions of the algorithm since they
// only have to deal with a subset of cases (finalizers only
// take a pointer or interface argument, Go Windows callbacks
// don't support floating point).
//
// It should be modified with care and are generally only
// modified when testing this package.
//
// It should never be set higher than its internal/abi
// constant counterparts, because the system relies on a
// structure that is at least large enough to hold the
// registers the system supports.
//
// Protected by finlock.
var Stubs_ptr_IntArgRegs = &intArgRegs
