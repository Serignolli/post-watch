package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"portwatch/internal/scanner"
	"portwatch/web"
)

const basePort = 8090
const maxPort = 8099

func main() {
	s := scanner.New()
	srv := &http.Server{}

	stop := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}

	srv.Handler = web.NewMux(s, stop)

	ln := listen()
	if ln == nil {
		fmt.Printf("portwatch: nenhuma porta disponível entre %d e %d.\n", basePort, maxPort)
		return
	}

	addr := "http://" + ln.Addr().String()
	openBrowser(addr)
	_ = srv.Serve(ln)
}

func listen() net.Listener {
	for port := basePort; port <= maxPort; port++ {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			return ln
		}
	}
	return nil
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
