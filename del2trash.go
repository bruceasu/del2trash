package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	FO_DELETE          = 3
	FOF_ALLOWUNDO      = 0x40
	FOF_NOCONFIRMATION = 0x10
)

type SHFILEOPSTRUCTW struct {
	Hwnd                  uintptr
	WFunc                 uint32
	PFrom                 *uint16
	PTo                   *uint16
	FFlags                uint16
	FAnyOperationsAborted int32
	HNameMappings         uintptr
	LpszProgressTitle     *uint16
}

var (
	shell32             = syscall.NewLazyDLL("shell32.dll")
	procSHFileOperation = shell32.NewProc("SHFileOperationW")
)

func SHFileOperation(lpFileOp *SHFILEOPSTRUCTW) int32 {
	ret, _, _ := procSHFileOperation.Call(uintptr(unsafe.Pointer(lpFileOp)))
	return int32(ret)
}


func toDoubleNullUTF16Ptr(path string) *uint16 {
	// Windows 要求双 null 结尾
	// StringToUTF16 已经带一个结尾 \0，我们再补一个
	u := syscall.StringToUTF16(path)
	u = append(u, 0) // 再加一个 \0，形成双 NUL 结尾
	return &u[0]
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: del2trash.exe <File or Directory>")
		return
	}

	path := os.Args[1]

	op := &SHFILEOPSTRUCTW{
		WFunc:  FO_DELETE,
		PFrom:  toDoubleNullUTF16Ptr(path),
		FFlags: FOF_ALLOWUNDO | FOF_NOCONFIRMATION,
	}

	res := SHFileOperation(op)
	if res == 0 {
		fmt.Println("It has been relocated to the Recycle Bin: ", path)
	} else {
		fmt.Printf("The deletion has failed. Error code: %d\n", res)
	}
}
