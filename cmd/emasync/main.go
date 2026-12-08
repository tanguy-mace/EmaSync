package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"time"

	"github.com/yuyugnat/emasync/internal/config"
	"github.com/yuyugnat/emasync/internal/netboot"
	"github.com/yuyugnat/emasync/internal/server"
)

func main() {
	netboot.Init()

	defaultHost := os.Getenv("EMASYNC_HOST")
	if defaultHost == "" {
		defaultHost = "127.0.0.1"
	}
	defaultPort := 8420
	if p, err := strconv.Atoi(os.Getenv("EMASYNC_PORT")); err == nil && p > 0 {
		defaultPort = p
	}
	envNoBrowser := os.Getenv("EMASYNC_NO_BROWSER") == "1" || os.Getenv("EMASYNC_NO_BROWSER") == "true"

	host := flag.String("host", defaultHost, "Adresse d'écoute")
	port := flag.Int("port", defaultPort, "Port HTTP d'écoute")
	noBrowser := flag.Bool("no-browser", envNoBrowser, "Ne pas ouvrir automatiquement le navigateur")
	flag.Parse()

	// Single-instance check: if EmaSync is already running on the target port, just open the browser
	existingURL := fmt.Sprintf("http://127.0.0.1:%d", *port)
	if !*noBrowser && isEmaSyncAlive(existingURL) {
		openBrowser(existingURL)
		return
	}

	store, err := config.NewStore()
	if err != nil {
		log.Fatalf("Erreur initialisation stockage: %v", err)
	}

	addr := fmt.Sprintf("%s:%d", *host, *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil && *port != 0 {
		// Port busy by another service: fall back to a free local port
		ln, err = net.Listen("tcp", fmt.Sprintf("%s:0", *host))
	}
	if err != nil {
		log.Fatalf("Impossible d'écouter sur %s: %v", addr, err)
	}

	actualPort := ln.Addr().(*net.TCPAddr).Port
	launchURL := fmt.Sprintf("http://127.0.0.1:%d", actualPort)

	srv := server.New(store)
	httpServer := &http.Server{
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 15 * time.Second,
	}

	if !*noBrowser {
		go func() {
			time.Sleep(180 * time.Millisecond)
			openBrowser(launchURL)
		}()
	}

	log.Printf("EmaSync actif sur %s", launchURL)
	if err := httpServer.Serve(ln); err != nil {
		log.Fatalf("Arrêt serveur: %v", err)
	}
}

func isEmaSyncAlive(baseURL string) bool {
	c := &http.Client{Timeout: 400 * time.Millisecond}
	resp, err := c.Get(baseURL + "/api/health")
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func openBrowser(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}
