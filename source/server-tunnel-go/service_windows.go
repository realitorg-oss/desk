package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	serviceName = "desk"
	startHint   = "desk service install, or Restart-Service desk once installed"
)

func defaultStateDir() string { return filepath.Join(os.Getenv("ProgramData"), "desk") }

const stateSecurity = "O:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FA;;;LS)"

// secureStateDir creates the state folder (tunnel keys, authority) at once with an ACL of its own: SYSTEM, the
// administrators and the service's account, LocalService; ProgramData lets every user read, and create folders.
// An existing folder is used only as desk creates it, never taken over: a link, another owner or another ACL is
// refused.
func secureStateDir() error {
	dir := stateDir()
	descriptor, err := windows.SecurityDescriptorFromString(stateSecurity)
	if err != nil {
		return err
	}
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	err = windows.CreateDirectory(path, &windows.SecurityAttributes{
		Length:             uint32(unsafe.Sizeof(windows.SecurityAttributes{})),
		SecurityDescriptor: descriptor,
	})
	if err == nil || !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return err
	}
	refuse := func(reason string) error {
		return fmt.Errorf("%s %s, as desk does not create it: delete it, then join again", dir, reason)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return refuse("is not a plain folder")
	}
	current, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	owner, _, err := current.Owner()
	if err != nil {
		return err
	}
	if !owner.IsWellKnown(windows.WinBuiltinAdministratorsSid) && !owner.IsWellKnown(windows.WinLocalSystemSid) {
		return refuse("belongs to " + owner.String())
	}
	control, _, err := current.Control()
	if err != nil {
		return err
	}
	dacl, _, err := current.DACL()
	if err != nil {
		return err
	}
	if control&windows.SE_DACL_PROTECTED == 0 || dacl == nil {
		return refuse("inherits its access")
	}
	for i := uint32(0); i < uint32(dacl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return err
		}
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		if !sid.IsWellKnown(windows.WinLocalSystemSid) && !sid.IsWellKnown(windows.WinBuiltinAdministratorsSid) &&
			!sid.IsWellKnown(windows.WinLocalServiceSid) {
			return refuse("lets " + sid.String() + " in")
		}
	}
	return nil
}

// runService runs the machine under the service manager when started by it, writing its log to desk.log.
func runService(run func()) {
	service, err := svc.IsWindowsService()
	if err != nil || !service {
		run()
		return
	}
	if err := secureStateDir(); err != nil {
		log.Fatal(err)
	}
	if file, err := os.OpenFile(filepath.Join(stateDir(), "desk.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		log.SetOutput(file)
	}
	if err := svc.Run(serviceName, handler{run}); err != nil {
		log.Fatal(err)
	}
}

type handler struct{ run func() }

func (h handler) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	go h.run()
	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for request := range requests {
		switch request.Cmd {
		case svc.Interrogate:
			status <- request.CurrentStatus
		case svc.Stop, svc.Shutdown:
			status <- svc.Status{State: svc.StopPending}
			return false, 0
		}
	}
	return false, 0
}

// installService copies desk.exe to %ProgramFiles%\Desk, which only the administrators may write (a service
// started from a user's folder would run whatever that user puts there), registers it as an automatic service of
// LocalService, restarted when it stops, and starts it.
func installService() error {
	source, err := os.Executable()
	if err != nil {
		return err
	}
	executable := filepath.Join(os.Getenv("ProgramFiles"), "Desk", "desk.exe")
	if !strings.EqualFold(filepath.Clean(source), executable) {
		if err := os.MkdirAll(filepath.Dir(executable), 0o755); err != nil {
			return err
		}
		data, err := os.ReadFile(source)
		if err != nil {
			return err
		}
		if err := os.WriteFile(executable, data, 0o755); err != nil {
			return err
		}
	}
	manager, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer manager.Disconnect()
	service, err := manager.CreateService(serviceName, executable, mgr.Config{
		DisplayName:      "Desk",
		Description:      "Desk machine: joins the relay, serves this computer in the tunnel.",
		StartType:        mgr.StartAutomatic,
		ServiceStartName: `NT AUTHORITY\LocalService`,
	}, "serve")
	if err != nil {
		return err
	}
	defer service.Close()
	if err := service.SetRecoveryActions([]mgr.RecoveryAction{{Type: mgr.ServiceRestart, Delay: 5 * time.Second}}, 86400); err != nil {
		return err
	}
	return service.Start()
}

func uninstallService() error {
	manager, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer manager.Disconnect()
	service, err := manager.OpenService(serviceName)
	if err != nil {
		return fmt.Errorf("service %s: %w", serviceName, err)
	}
	defer service.Close()
	service.Control(svc.Stop)
	return service.Delete()
}
