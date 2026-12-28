//go:build windows

// Yks Net Takip!! başlatıcısı: sayfayı %APPDATA%\NetTakip içine yazar ve
// kendi penceresinde (WebView2) açar. WebView2 yoksa Edge'e düşer.
package main

import (
	_ "embed"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

//go:embed index.html
var page []byte

var user32 = syscall.NewLazyDLL("user32.dll")

func main() {
	if err := run(); err != nil {
		msg, _ := syscall.UTF16PtrFromString("Yks Net Takip!! açılamadı: " + err.Error())
		title, _ := syscall.UTF16PtrFromString("Yks Net Takip!!")
		user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10)
	}
}

func hasRuntime() bool {
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		m, _ := filepath.Glob(filepath.Join(os.Getenv(env), "Microsoft", "EdgeWebView", "Application", "*", "msedgewebview2.exe"))
		if len(m) > 0 {
			return true
		}
	}
	return false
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

	if hasRuntime() {
		w := webview2.NewWithOptions(webview2.WebViewOptions{
			AutoFocus: true,
			DataPath:  filepath.Join(dir, "webview"),
			WindowOptions: webview2.WindowOptions{
				Title: "Yks Net Takip!!", Width: 1300, Height: 850, IconId: 1, Center: true,
			},
		})
		if w != nil {
			defer w.Destroy()
			user32.NewProc("ShowWindow").Call(uintptr(w.Window()), 3) // tam ekran boyutu (maximize)
			w.Navigate(u.String())
			w.Run()
			return nil
		}
	}
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		edge := filepath.Join(os.Getenv(env), "Microsoft", "Edge", "Application", "msedge.exe")
		if _, err := os.Stat(edge); err == nil {
			return exec.Command(edge, "--app="+u.String()).Start()
		}
	}
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", file).Start()
}
