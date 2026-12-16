package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/hitraa/siyi-sdk-go"
	"github.com/hitraa/siyi-sdk-go/pkg/protocol"
	"github.com/hitraa/siyi-sdk-go/web"
)

func main() {
	port := flag.Int("port", 8082, "Web UI HTTP listening port")
	cameraIP := flag.String("ip", "", "Target SIYI gimbal camera IP address (default: auto-detect or 192.168.144.25)")
	serialPort := flag.String("serial", "", "Serial device path (e.g. /dev/ttyUSB0 or COM3)")
	baudRate := flag.Int("baud", protocol.DefaultBaudRate, "Serial baud rate")
	useTCP := flag.Bool("tcp", false, "Use TCP instead of UDP for IP connection")
	autoDetect := flag.Bool("auto", true, "Auto-detect SIYI device on startup when -ip/-serial are omitted")
	noBrowser := flag.Bool("no-browser", false, "Do not automatically open the Web UI in a browser")
	appMode := flag.Bool("app", false, "Launch in a dedicated Chromium/Chrome/Edge app window if available")
	showVersion := flag.Bool("v", false, "Print version and exit")
	showVersionLong := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *showVersion || *showVersionLong {
		fmt.Printf("siyi-web version %s\n", siyi.Version)
		return
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	transportMode := "udp"
	if *serialPort != "" {
		transportMode = "serial"
	} else if *useTCP {
		transportMode = "tcp"
	}

	ip := *cameraIP
	shouldAuto := *autoDetect && *cameraIP == "" && *serialPort == ""
	if ip == "" {
		ip = protocol.DefaultIP
	}

	srv := web.NewServer(web.Config{
		Port:       *port,
		CameraIP:   ip,
		Transport:  transportMode,
		SerialPort: *serialPort,
		BaudRate:   *baudRate,
		AutoDetect: shouldAuto,
		Logger:     logger,
	})

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		if err := srv.Start(ctx); err != nil {
			logger.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	uiURL := fmt.Sprintf("http://localhost:%d", *port)
	logger.Info("SIYI SDK Web UI running", "url", uiURL, "camera_ip", ip, "serial", *serialPort, "auto_detect", shouldAuto)

	if !*noBrowser {
		go func() {
			waitForServer(*port, 2*time.Second)
			if err := openUI(uiURL, *appMode); err != nil {
				logger.Warn("could not open browser automatically", "url", uiURL, "err", err)
			}
		}()
	}

	<-ctx.Done()
	logger.Info("shutting down server...")
	_ = srv.Stop(context.Background())
}

func waitForServer(port int, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 150*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func openUI(url string, appMode bool) error {
	if appMode {
		for _, bin := range []string{"google-chrome", "chromium", "chromium-browser", "microsoft-edge", "msedge"} {
			if path, err := exec.LookPath(bin); err == nil {
				return exec.Command(path, "--app="+url, "--window-size=1360,860").Start()
			}
		}
	}

	switch runtime.GOOS {
	case "linux":
		return exec.Command("xdg-open", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}
