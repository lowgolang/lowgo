package runtime

// TODO[sema_export.go]: more semaphore funcs

type SemaRoot = semaRoot

type SemaProfileFlags = semaProfileFlags

const (
	Sema_semaBlockProfile semaProfileFlags = 1 << iota
	Sema_semaMutexProfile
)

func Sema_semacquire(addr *uint32) {
	semacquire(addr)
}

func Sema_semacquire1(addr *uint32, lifo bool, profile semaProfileFlags, skipframes int, reason waitReason) {
	semacquire1(addr, lifo, profile, skipframes, reason)
}

func Sema_semrelease(addr *uint32) {
	semrelease(addr)
}

func Sema_semrelease1(addr *uint32, handoff bool, skipframes int) {
	semrelease1(addr, handoff, skipframes)
}

func Sema_cansemacquire(addr *uint32) bool {
	return cansemacquire(addr)
}
