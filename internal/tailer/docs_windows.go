//go:build windows

package tailer

import (
	"syscall"
	"unsafe"
)

// FOLDERID_Documents: {FDD39AD0-238F-46AF-ADB4-6C85480369C7}
var folderIDDocuments = syscall.GUID{
	Data1: 0xFDD39AD0, Data2: 0x238F, Data3: 0x46AF,
	Data4: [8]byte{0xAD, 0xB4, 0x6C, 0x85, 0x48, 0x03, 0x69, 0xC7},
}

// documentsDir restituisce la cartella Documenti reale dell'utente, anche
// se è stata spostata (altro disco, OneDrive personale o aziendale).
// Restituisce "" se Windows non la fornisce.
func documentsDir() string {
	shell32 := syscall.NewLazyDLL("shell32.dll")
	ole32 := syscall.NewLazyDLL("ole32.dll")
	get := shell32.NewProc("SHGetKnownFolderPath")
	free := ole32.NewProc("CoTaskMemFree")
	if get.Find() != nil || free.Find() != nil {
		return ""
	}
	var p *uint16
	hr, _, _ := get.Call(uintptr(unsafe.Pointer(&folderIDDocuments)), 0, 0, uintptr(unsafe.Pointer(&p)))
	if p != nil {
		defer free.Call(uintptr(unsafe.Pointer(p)))
	}
	if hr != 0 || p == nil {
		return ""
	}
	return syscall.UTF16ToString(unsafe.Slice(p, 32768))
}
