package gui

import (
	"os"
	"syscall"
	"unsafe"
)

func pickerVolumes() ([]pickerVolume, error) {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	mask, _, err := kernel.NewProc("GetLogicalDrives").Call()
	if mask == 0 {
		return nil, err
	}
	volumeInfo := kernel.NewProc("GetVolumeInformationW")
	var volumes []pickerVolume
	for i := 0; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		path := string(rune('A'+i)) + `:\`
		dir, err := os.Open(path)
		if err != nil {
			continue
		}
		dir.Close()
		root, err := syscall.UTF16PtrFromString(path)
		if err != nil {
			continue
		}
		label := make([]uint16, 261)
		ok, _, _ := volumeInfo.Call(uintptr(unsafe.Pointer(root)), uintptr(unsafe.Pointer(&label[0])), uintptr(len(label)), 0, 0, 0, 0, 0)
		name := "Unidade " + path[:2]
		if ok != 0 && label[0] != 0 {
			name = syscall.UTF16ToString(label)
		}
		volumes = append(volumes, pickerVolume{name: name, path: path, detail: "Unidade acessível"})
	}
	return volumes, nil
}
