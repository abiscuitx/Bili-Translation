package launchd

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const Label = "com.local.bili-trans"

type Manager struct {
	Home string
}

func (m Manager) PlistPath() string {
	return filepath.Join(m.Home, "Library", "LaunchAgents", Label+".plist")
}

func (m Manager) logPath(stream string) string {
	return filepath.Join(m.Home, "Library", "Logs", "bili-trans."+stream+".log")
}

func (m Manager) domain() string { return fmt.Sprintf("gui/%d", os.Getuid()) }
func (m Manager) target() string { return m.domain() + "/" + Label }

type Status struct{ Installed, Loaded, Running bool }

func (m Manager) Status() (Status, error) {
	var state Status
	_, err := os.Stat(m.PlistPath())
	state.Installed = err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return state, err
	}
	output, err := launchctl("print", m.target())
	if notLoaded(output, err) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	state.Loaded = true
	for _, line := range strings.Split(output, "\n") {
		if strings.TrimSpace(line) == "state = running" {
			state.Running = true
			break
		}
	}
	return state, nil
}

func (m Manager) Install() error {
	bin := filepath.Join(m.Home, ".local", "bin", "bili-trans")
	if info, err := os.Stat(bin); err != nil || !info.Mode().IsRegular() || syscall.Access(bin, 1) != nil {
		bin, err = os.Executable()
		if err != nil {
			return err
		}
	}
	for _, dir := range []string{filepath.Dir(m.PlistPath()), filepath.Dir(m.logPath("out"))} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	return m.exclusive(func() error {
		old, err := os.ReadFile(m.PlistPath())
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		state, err := m.Status()
		if err != nil {
			return err
		}
		plist := []byte(fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>%s</string>
<key>ProgramArguments</key><array><string>%s</string><string>serve</string></array>
<key>RunAtLoad</key><true/>
<key>KeepAlive</key><true/>
<key>StandardOutPath</key><string>%s</string>
<key>StandardErrorPath</key><string>%s</string>
</dict></plist>
`, Label, escaped(bin), escaped(m.logPath("out")), escaped(m.logPath("err"))))
		if err := atomicWrite(m.PlistPath(), plist); err != nil {
			return err
		}
		restore := func() error {
			if old != nil {
				return atomicWrite(m.PlistPath(), old)
			}
			return os.Remove(m.PlistPath())
		}
		_, bootoutErr := launchctl("bootout", m.domain(), m.PlistPath())
		if bootoutErr != nil {
			current, probeErr := m.Status()
			if probeErr != nil || current.Loaded {
				return errors.Join(bootoutErr, probeErr, restore())
			}
		}
		if _, err := launchctl("bootstrap", m.domain(), m.PlistPath()); err != nil {
			restoreErr := restore()
			if state.Loaded && old != nil && restoreErr == nil {
				_, restoreErr = launchctl("bootstrap", m.domain(), m.PlistPath())
			}
			return errors.Join(err, restoreErr)
		}
		return nil
	})
}

func (m Manager) Uninstall() error {
	if _, err := os.Stat(filepath.Dir(m.PlistPath())); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return m.exclusive(func() error {
		state, err := m.Status()
		if err != nil {
			return err
		}
		if state.Loaded {
			if output, err := launchctl("bootout", m.target()); err != nil && !notLoaded(output, err) {
				return err
			}
		}
		if err := os.Remove(m.PlistPath()); !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	})
}

func (m Manager) Restart() error {
	_, err := launchctl("kickstart", "-k", m.target())
	return err
}

func (m Manager) Logs(w io.Writer) error {
	for _, stream := range []string{"out", "err"} {
		path := m.logPath(stream)
		fmt.Fprintf(w, "==> %s <==\n", path)
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(w, "(log file does not exist)")
			continue
		}
		cmd := exec.Command("/usr/bin/tail", "-n", "50", path)
		cmd.Stdout, cmd.Stderr = w, w
		if err := cmd.Run(); err != nil {
			return err
		}
	}
	return nil
}

func (m Manager) exclusive(action func() error) error {
	dir, err := os.Open(filepath.Dir(m.PlistPath()))
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := syscall.Flock(int(dir.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	return action()
}

func launchctl(args ...string) (string, error) {
	cmd := exec.Command("/bin/launchctl", args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	output, err := cmd.CombinedOutput()
	result := strings.TrimSpace(string(output))
	if err != nil {
		return result, fmt.Errorf("launchctl %s: %w (%s)", args[0], err, result)
	}
	return result, nil
}

func notLoaded(output string, err error) bool {
	return err != nil && strings.Contains(output, "Could not find service")
}

func escaped(value string) string {
	var out strings.Builder
	_ = xml.EscapeText(&out, []byte(value))
	return out.String()
}

func atomicWrite(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".bili-trans-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
