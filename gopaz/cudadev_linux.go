//go:build linux

package main

import (
	"bytes"
	"fmt"
	"unsafe"
)

// cudaDevices lists CUDA-capable GPUs through the NVIDIA driver API
// (libcuda.so.1). It returns nil when the driver is absent or unusable.
func cudaDevices() []deviceInfo {
	h, err := openLib("libcuda.so.1")
	if err != nil {
		Debugf("cuda: %v", err)
		return nil
	}
	initFn, err := sym(h, "cuInit")
	if err != nil {
		return nil
	}
	countFn, err := sym(h, "cuDeviceGetCount")
	if err != nil {
		return nil
	}
	getName, err := sym(h, "cuDeviceGetName")
	if err != nil {
		return nil
	}
	totalMem, _ := sym(h, "cuDeviceTotalMem_v2")
	memOK := totalMem != 0
	if !memOK {
		totalMem, _ = sym(h, "cuDeviceTotalMem")
		memOK = totalMem != 0
	}
	if r := syscallN(initFn, 0); r != 0 {
		Debugf("cuda: cuInit failed: %d", r)
		return nil
	}
	var n int32
	if r := syscallN(countFn, uintptr(unsafe.Pointer(&n))); r != 0 {
		Debugf("cuda: cuDeviceGetCount failed: %d", r)
		return nil
	}
	var out []deviceInfo
	for i := int32(0); i < n; i++ {
		buf := make([]byte, 256)
		if r := syscallN(getName, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(i)); r != 0 {
			continue
		}
		var mem uint64
		if memOK {
			syscallN(totalMem, uintptr(unsafe.Pointer(&mem)), uintptr(i))
		}
		name := buf
		if before, _, ok := bytes.Cut(buf, []byte{0}); ok {
			name = before
		}
		out = append(out, deviceInfo{
			ID:      fmt.Sprintf("%d", i),
			Display: cudaDeviceDisplay(string(name), mem),
		})
	}
	return out
}
