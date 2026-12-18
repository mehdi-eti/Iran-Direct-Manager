package main

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"directmanager/internal/host"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

type Desktop struct {
	context context.Context
	local   *host.Host
	failure error
	client  *http.Client
}
type Response struct {
	Status int    `json:"status"`
	Body   string `json:"body"`
}

func (d *Desktop) Request(method, path, body string) Response {
	if !strings.HasPrefix(path, "/api/v1/") || len(body) > 2<<20 || len(path) > 2048 {
		return Response{400, `{"error":"Invalid desktop request"}`}
	}
	req, err := http.NewRequestWithContext(d.context, method, "http://iran-direct-manager"+path, strings.NewReader(body))
	if err != nil {
		return Response{400, `{"error":"Invalid desktop request"}`}
	}
	req.Header.Set("Content-Type", "application/json")
	if d.failure != nil {
		return Response{503, `{"error":"Could not open the portable application database"}`}
	}
	if d.local != nil {
		recorder := httptest.NewRecorder()
		d.local.HTTP.ServeHTTP(recorder, req)
		return Response{recorder.Code, recorder.Body.String()}
	}
	response, err := d.client.Do(req)
	if err != nil {
		return Response{503, `{"error":"Cannot reach the routing service. Verify that it is installed, running, and accessible to this Windows account"}`}
	}
	defer response.Body.Close()
	var result bytes.Buffer
	if _, err = io.Copy(&result, io.LimitReader(response.Body, 8<<20)); err != nil {
		return Response{503, `{"error":"Could not read the routing service response"}`}
	}
	return Response{response.StatusCode, result.String()}
}
func (d *Desktop) startup(ctx context.Context) {
	d.context = ctx
}
func (d *Desktop) Exit() {
	runtime.Quit(d.context)
}

type ProfileFile struct {
	Name    string `json:"name"`
	Content string `json:"content"`
	Error   string `json:"error"`
}

func (d *Desktop) ChooseWireGuardFile() ProfileFile {
	path, err := runtime.OpenFileDialog(d.context, runtime.OpenDialogOptions{
		Title:   "Select WireGuard configuration",
		Filters: []runtime.FileFilter{{DisplayName: "WireGuard configuration (*.conf)", Pattern: "*.conf"}, {DisplayName: "All files", Pattern: "*"}},
	})
	if err != nil {
		return ProfileFile{Error: "Could not open the file picker"}
	}
	if path == "" {
		return ProfileFile{}
	}
	file, err := os.Open(path)
	if err != nil {
		return ProfileFile{Error: "Could not read the selected configuration"}
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, 65537))
	if err != nil {
		return ProfileFile{Error: "Could not read the selected configuration"}
	}
	if len(content) > 65536 {
		return ProfileFile{Error: "The profile exceeds 64 KB"}
	}
	return ProfileFile{Name: filepath.Base(path), Content: string(content)}
}
func main() {
	frontend, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		panic(err)
	}
	d := &Desktop{}
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	if _, err = os.Stat(filepath.Join(filepath.Dir(exe), "portable.flag")); err == nil {
		root, e := os.UserConfigDir()
		if e == nil {
			d.local, e = host.Open(filepath.Join(root, "IranDirectManager Portable"))
		}
		d.failure = e
	} else {
		d.client = host.Client()
	}
	err = wails.Run(&options.App{
		Title: "Iran Direct Manager", Width: 1240, Height: 820, MinWidth: 780, MinHeight: 560,
		BackgroundColour: options.NewRGB(16, 19, 24),
		AssetServer:      &assetserver.Options{Assets: frontend},
		OnStartup:        d.startup,
		OnShutdown: func(context.Context) {
			if d.local != nil {
				_ = d.local.Close()
			}
		},
		Bind: []any{d},
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		panic(err)
	}
}
