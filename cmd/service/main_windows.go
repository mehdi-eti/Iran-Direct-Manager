package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"directmanager/internal/host"
	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const registryPath = `SOFTWARE\IranDirectManager`

type service struct{}

func (service) Execute(_ []string, requests <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	changes <- svc.Status{State: svc.StartPending}
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, registryPath, registry.QUERY_VALUE)
	if err != nil {
		return true, 1
	}
	owner, _, err := key.GetStringValue("Owner")
	key.Close()
	if err != nil {
		return true, 2
	}
	sid, err := windows.StringToSid(owner)
	if err != nil {
		return true, 3
	}
	listener, err := winio.ListenPipe(host.Pipe, &winio.PipeConfig{SecurityDescriptor: "D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GRGW;;;" + sid.String() + ")"})
	if err != nil {
		return true, 4
	}
	defer listener.Close()
	base, err := os.UserConfigDir()
	if err != nil {
		return true, 5
	}
	local, err := host.Open(filepath.Join(base, "IranDirectManager"))
	if err != nil {
		return true, 6
	}
	server := &http.Server{Handler: local.HTTP, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 75 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	running := svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	changes <- running
	local.App.AutoStart()
	exit := uint32(0)
loop:
	for {
		select {
		case req, ok := <-requests:
			if !ok {
				break loop
			}
			switch req.Cmd {
			case svc.Stop, svc.Shutdown:
				break loop
			case svc.Interrogate:
				changes <- running
			}
		case err := <-failed:
			if !errors.Is(err, http.ErrServerClosed) {
				exit = 7
			}
			break loop
		}
	}
	changes <- svc.Status{State: svc.StopPending, WaitHint: 20000}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
	_ = server.Close()
	if err = local.Close(); err != nil {
		return true, 8
	}
	return exit != 0, exit
}
func install() error {
	platform, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer platform.Disconnect()
	if existing, err := platform.OpenService(host.Name); err == nil {
		existing.Close()
		return errors.New("Remove the previous application installation before installing this version")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	key, _, err := registry.CreateKey(registry.LOCAL_MACHINE, registryPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if err = key.SetStringValue("Owner", user.User.Sid.String()); err != nil {
		return err
	}
	s, err := platform.CreateService(host.Name, exe, mgr.Config{DisplayName: "Iran Direct Manager", Description: "Manages the application-owned WireGuard routing engine", StartType: mgr.StartAutomatic, ServiceStartName: "LocalSystem"})
	if err != nil {
		_ = key.DeleteValue("Owner")
		return err
	}
	defer s.Close()
	err = s.SetRecoveryActions([]mgr.RecoveryAction{{Type: mgr.ServiceRestart, Delay: 10 * time.Second}, {Type: mgr.ServiceRestart, Delay: 30 * time.Second}}, 86400)
	if err == nil {
		err = s.Start()
	}
	if err == nil {
		deadline := time.Now().Add(20 * time.Second)
		for time.Now().Before(deadline) {
			status, queryErr := s.Query()
			if queryErr != nil {
				err = queryErr
				break
			}
			if status.State == svc.Running {
				return nil
			}
			if status.State == svc.Stopped {
				err = errors.New("Routing service stopped during startup")
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		if err == nil {
			err = errors.New("Routing service startup timed out")
		}
	}
	_, _ = s.Control(svc.Stop)
	_ = s.Delete()
	_ = key.DeleteValue("Owner")
	return err
}
func uninstall() error {
	platform, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer platform.Disconnect()
	s, err := platform.OpenService(host.Name)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil
	}
	if err != nil {
		return err
	}
	defer s.Close()
	_, _ = s.Control(svc.Stop)
	until := time.Now().Add(45 * time.Second)
	for {
		status, err := s.Query()
		if err != nil {
			return err
		}
		if status.State == svc.Stopped {
			break
		}
		if time.Now().After(until) {
			return errors.New("Routing service did not stop")
		}
		time.Sleep(250 * time.Millisecond)
	}
	if err = s.Delete(); err != nil {
		return err
	}
	return registry.DeleteKey(registry.LOCAL_MACHINE, registryPath)
}
func main() {
	var err error
	switch strings.Join(os.Args[1:], " ") {
	case "--install":
		err = install()
	case "--uninstall":
		err = uninstall()
	default:
		err = svc.Run(host.Name, service{})
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
