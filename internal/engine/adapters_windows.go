package engine

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

type Adapter struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Up          bool   `json:"up"`
	Conflict    bool   `json:"conflict"`
	Metric4     uint32 `json:"metric4"`
	Metric6     uint32 `json:"metric6"`
}

func Adapters() ([]Adapter, error) {
	size := uint32(15000)
	for range 3 {
		storage := make([]byte, size)
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&storage[0]))
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, 0, 0, first, &size)
		if errors.Is(err, windows.ERROR_BUFFER_OVERFLOW) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out := []Adapter{}
		for row := first; row != nil; row = row.Next {
			name := windows.UTF16PtrToString(row.FriendlyName)
			description := windows.UTF16PtrToString(row.Description)
			out = append(out, Adapter{name, description, row.OperStatus == 1, !IsOwnInterface(name) && Conflict(description+" "+name), row.Ipv4Metric, row.Ipv6Metric})
		}
		return out, nil
	}
	return nil, errors.New("Adapter list changed repeatedly")
}
