//go:build windows

// Net Takip başlatıcısı: sayfayı %APPDATA%\NetTakip içine yazar ve açar.
package main

import (
	_ "embed"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

//go:embed index.html
var page []byte

func main() {
	if err := run(); err != nil {
		msg, _ := syscall.UTF16PtrFromString("Yks Net Takip!! açılamadı: " + err.Error())
		title, _ := syscall.UTF16PtrFromString("Yks Net Takip!!")
		syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10)
	}
}

func run() error {
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(base, "NetTakip")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file := filepath.Join(dir, "index.html")
	if err := os.WriteFile(file, page, 0o644); err != nil {
		return err
	}
	u := url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(file)}
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		edge := filepath.Join(os.Getenv(env), "Microsoft", "Edge", "Application", "msedge.exe")
		if _, err := os.Stat(edge); err == nil {
			return exec.Command(edge, "--app="+u.String()).Start()
		}
	}
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", file).Start()
}
