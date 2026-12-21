package cli

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"dingofs-test/internal/report"
)

const control = ".runtime/report.sock"

func reportControl(action string) string {
	c, err := net.DialTimeout("unix", control, time.Second)
	if err != nil {
		return ""
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(time.Second))
	fmt.Fprintln(c, action)
	b, _ := io.ReadAll(io.LimitReader(c, 128))
	return strings.TrimSpace(string(b))
}
func runningReports() string { return reportControl("status") }

func manageReports(action string, out io.Writer) error {
	if action == "_serve" {
		return runReports()
	}
	addr := runningReports()
	if action == "stop" || action == "restart" {
		if addr != "" {
			reportControl("stop")
			for i := 0; i < 50 && runningReports() != ""; i++ {
				time.Sleep(100 * time.Millisecond)
			}
			if runningReports() != "" {
				return fmt.Errorf("报告服务未停止")
			}
		}
		if action == "stop" {
			fmt.Fprintln(out, "报告服务已停止")
			return nil
		}
		addr = ""
	}
	if addr == "" {
		if action == "status" {
			return fmt.Errorf("报告服务未运行")
		}
		if err := privateTree(".runtime"); err != nil {
			return err
		}
		if err := os.Chmod(".runtime", 0700); err != nil {
			return err
		}
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		log, err := os.OpenFile(".runtime/report.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		defer log.Close()
		cmd := exec.Command(exe, "devtest", "report", "_serve")
		cmd.Stdout = log
		cmd.Stderr = log
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err = cmd.Start(); err != nil {
			return err
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		for i := 0; i < 1200; i++ {
			select {
			case <-done:
				return fmt.Errorf("启动失败，请查看 .runtime/report.log")
			case <-time.After(100 * time.Millisecond):
			}
			if addr = runningReports(); addr != "" {
				break
			}
		}
		if addr == "" {
			return fmt.Errorf("启动超时，请查看 .runtime/report.log")
		}
	}
	fmt.Fprintf(out, "报告入口 http://%s/view/\n", addr)
	return nil
}

func runReports() error {
	addr := os.Getenv("DINGOFS_REPORT_ADDR")
	if addr == "" {
		addr = "10.220.32.16:8890"
	}
	lock, err := os.OpenFile(".runtime/report.lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	os.Remove(control)
	return report.ServeTeam("output", addr, func(next http.Handler) http.Handler {
		ln, e := net.Listen("unix", control)
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		go func() {
			for {
				c, e := ln.Accept()
				if e != nil {
					return
				}
				c.SetDeadline(time.Now().Add(time.Second))
				var cmd string
				fmt.Fscanln(c, &cmd)
				if cmd == "stop" {
					ln.Close()
					os.Exit(0)
				}
				fmt.Fprintln(c, addr)
				c.Close()
			}
		}()
		return teamHandler(addr, next)
	})
}

func teamHandler(addr string, next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(host)
		if r.Host != addr || !(ip.IsPrivate() || ip.IsLoopback()) {
			http.Error(w, "仅限内网", 403)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "只读", 405)
			return
		}
		p := r.URL.Path
		if p == "/" || p == "/view" {
			http.Redirect(w, r, "/view/", 303)
			return
		}
		if !strings.HasPrefix(p, "/view/") {
			http.NotFound(w, r)
			return
		}
		serveTeamPage(w, r, next)
	})
}
