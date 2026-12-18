package wireguard

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

func Protect(raw []byte) ([]byte, error)   { return crypt(raw, true) }
func Unprotect(raw []byte) ([]byte, error) { return crypt(raw, false) }
func crypt(raw []byte, protect bool) ([]byte, error) {
	if len(raw) == 0 {
		return nil, errors.New("WireGuard keys are missing")
	}
	in := windows.DataBlob{Size: uint32(len(raw)), Data: &raw[0]}
	var out windows.DataBlob
	var err error
	if protect {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	}
	if err != nil {
		return nil, errors.New("Windows could not access the protected WireGuard keys")
	}
	defer windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(out.Data))))
	bytes := unsafe.Slice(out.Data, int(out.Size))
	defer clear(bytes)
	return append([]byte(nil), bytes...), nil
}
