package host

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"directmanager/internal/api"
	"directmanager/internal/control"
	"directmanager/internal/engine"
	"directmanager/internal/state"
	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

const Name = "IranDirectManager"
const Pipe = `\\.\pipe\IranDirectManager.v1`

type Host struct {
	App    *control.App
	HTTP   http.Handler
	cancel context.CancelFunc
	done   chan struct{}
	lock   *os.File
}

func Open(root string) (*Host, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	filename, err := windows.UTF16PtrFromString(filepath.Join(root, "state.lock"))
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(filename, windows.GENERIC_WRITE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, errors.New("Another instance may be using the application database")
	}
	lock := os.NewFile(uintptr(handle), "state.lock")
	db, err := state.Open(filepath.Join(root, "state.db"))
	if err != nil {
		lock.Close()
		return nil, err
	}
	app, err := control.New(db, &engine.Runtime{})
	if err != nil {
		db.Close()
		lock.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	h := &Host{app, api.New(app), cancel, make(chan struct{}), lock}
	go func() { defer close(h.done); app.Background(ctx) }()
	return h, nil
}
func (h *Host) Close() error {
	h.cancel()
	<-h.done
	return errors.Join(h.App.Close(), h.lock.Close())
}
func Client() *http.Client {
	return &http.Client{Timeout: 75 * time.Second, Transport: &http.Transport{DialContext: dial}}
}
func dial(ctx context.Context, _, _ string) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return nil, err
	}
	defer windows.CloseServiceHandle(manager)
	name, err := windows.UTF16PtrFromString(Name)
	if err != nil {
		return nil, err
	}
	service, err := windows.OpenService(manager, name, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return nil, err
	}
	defer windows.CloseServiceHandle(service)
	connection, err := winio.DialPipeContext(ctx, Pipe)
	if err != nil {
		return nil, err
	}
	fd, ok := connection.(interface{ Fd() uintptr })
	if !ok {
		connection.Close()
		return nil, errors.New("Could not verify the routing service pipe")
	}
	var pid uint32
	if err = windows.GetNamedPipeServerProcessId(windows.Handle(fd.Fd()), &pid); err != nil {
		connection.Close()
		return nil, err
	}
	var status windows.SERVICE_STATUS_PROCESS
	var needed uint32
	err = windows.QueryServiceStatusEx(service, windows.SC_STATUS_PROCESS_INFO, (*byte)(unsafe.Pointer(&status)), uint32(unsafe.Sizeof(status)), &needed)
	if err != nil || pid == 0 || pid != status.ProcessId || status.CurrentState != windows.SERVICE_RUNNING {
		connection.Close()
		return nil, errors.New("The pipe server does not match the running Windows service")
	}
	return connection, nil
}
