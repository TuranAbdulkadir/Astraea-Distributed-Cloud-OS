package runtime

/*
#cgo CFLAGS: -I../runtime_c
#include "container.h"
#include <stdlib.h>
*/
import "C"
import (
	"fmt"
	"unsafe"
)

// ContainerRuntime manages the lifecycle of isolated processes (containers).
type ContainerRuntime struct {
	ActiveContainers map[string]int // Map of container ID to PID
}

func NewContainerRuntime() *ContainerRuntime {
	return &ContainerRuntime{
		ActiveContainers: make(map[string]int),
	}
}

func (cr *ContainerRuntime) RunContainer(id, hostname, rootfs, command string) error {
	fmt.Printf("[Runtime-Go] Requesting C Engine to launch container %s...\n", id)

	// Convert Go strings to C strings
	cHostname := C.CString(hostname)
	cRootfs := C.CString(rootfs)
	cCommand := C.CString(command)

	// Free C strings when done
	defer C.free(unsafe.Pointer(cHostname))
	defer C.free(unsafe.Pointer(cRootfs))
	defer C.free(unsafe.Pointer(cCommand))

	config := C.ContainerConfig{
		hostname:    cHostname,
		rootfs_path: cRootfs,
		command:     cCommand,
	}

	// Call the C function that uses the `clone` syscall and Linux Namespaces
	pid := C.launch_isolated_container(&config)

	if pid == -1 {
		return fmt.Errorf("failed to launch container %s (ensure root privileges on Linux)", id)
	}

	cr.ActiveContainers[id] = int(pid)
	return nil
}
