//go:build windows

package win32

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32Inst          = windows.NewLazySystemDLL("user32.dll")
	procRegisterWinMsg  = user32Inst.NewProc("RegisterWindowMessageW")
	procPostMessageW    = user32Inst.NewProc("PostMessageW")
)

const hwndBroadcast = 0xFFFF

// AcquireSingleInstance creates a named mutex. If another instance already owns it,
// it broadcasts the show-manager message and returns alreadyRunning=true.
func AcquireSingleInstance(mutexName, showMsgName string) (windows.Handle, uint32, bool, error) {
	msgPtr, err := windows.UTF16PtrFromString(showMsgName)
	if err != nil {
		return 0, 0, false, err
	}
	msgID, _, _ := procRegisterWinMsg.Call(uintptr(unsafe.Pointer(msgPtr)))

	namePtr, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return 0, uint32(msgID), false, err
	}
	h, err := windows.CreateMutex(nil, false, namePtr)
	if err == windows.ERROR_ALREADY_EXISTS {
		if msgID != 0 {
			_, _, _ = procPostMessageW.Call(hwndBroadcast, msgID, 0, 0)
		}
		if h != 0 {
			_ = windows.CloseHandle(h)
		}
		return 0, uint32(msgID), true, nil
	}
	if err != nil {
		return 0, uint32(msgID), false, err
	}
	return h, uint32(msgID), false, nil
}
