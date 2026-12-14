package main

import (
	"encoding/json"
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
)

func run() error {
	mode := flag.String("mode", "main", "main, game, or offline-audit")
	listen := flag.String("listen", "127.0.0.1:28780", "loopback only")
	config := flag.String("config", "", "private JSON config")
	state := flag.String("state", "", "private state file")
	displayConfig := flag.String("display-config", "", "optional isolated read-only LAN TLS config")
	boardConfig := flag.String("board-config", "", "optional isolated board LAN TLS config")
	game := flag.String("game-bin", "", "independent candidate game executable")
	resultDir := flag.String("game-results", "", "private game results directory")
	admissionLease := flag.Bool("admission-lease",false,"require local supervisor admission renewal")
	flag.Parse()
	if *mode == "offline-compare" {
  if *config==""||*state==""||*displayConfig!=""||*boardConfig!=""||*game!=""||*resultDir!=""||*admissionLease||flag.NArg()!=0{return errors.New("invalid offline compare arguments")}
  v,e:=offlineCrossRecordAudit(*config,*state);if e!=nil{return errors.New("offline comparison unavailable")};return json.NewEncoder(os.Stdout).Encode(v)
 }
 if *mode == "offline-audit" {
  if *config==""||*state==""||*displayConfig!=""||*boardConfig!=""||*game!=""||*resultDir!=""||*admissionLease||flag.NArg()!=0{return errors.New("invalid offline audit arguments")}
  v,e:=offlineStateAudit(*config,*state);if e!=nil{return errors.New("offline state audit unavailable")};return json.NewEncoder(os.Stdout).Encode(v)
 }
	if *mode == "combined" { return errors.New("P6 candidate: run main and game as independently supervised processes; combined child ownership disabled") }
	if *mode != "main" && *mode != "game" {
		return errors.New("invalid mode")
	}
	var child *exec.Cmd
	var childDone chan error
	var gameRunning atomic.Bool
	if *mode != "main" {
		if *game == "" || *resultDir == "" {
			return errors.New("game binary and results directory required")
		}
		if e := os.MkdirAll(*resultDir, 0700); e != nil {
			return e
		}
		logPath := filepath.Join(*resultDir, "game-private.log")
		f, e := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		defer f.Close()
		child = exec.Command(*game, "serve")
		child.Env = append(os.Environ(), "HOJA_RESULT_DIR="+*resultDir)
		child.Stdout = f
		child.Stderr = f
		if e = child.Start(); e != nil {
			return e
		}
		gameRunning.Store(true)
		childDone = make(chan error, 1)
		go func() { e := child.Wait(); gameRunning.Store(false); childDone <- e }()
		defer func() {
			if child.Process != nil && gameRunning.Load() {
				_ = child.Process.Kill()
				<-childDone
			}
		}()
	}
	if *mode == "game" {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		defer signal.Stop(sig)
		select {
		case e := <-childDone:
			return e
		case <-sig:
			_ = child.Process.Signal(syscall.SIGTERM)
			e := <-childDone
			if e != nil {
				if _, ok := e.(*exec.ExitError); ok {
					return nil
				}
			}
			return e
		}
	}
	host, _, e := net.SplitHostPort(*listen)
	if e != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		return errors.New("candidate listener must be loopback")
	}
	if *config == "" || *state == "" {
		return errors.New("config and state required")
	}
	b, e := os.ReadFile(*config)
	if e != nil {
		return e
	}
	var cfg Config
	if e = json.Unmarshal(b, &cfg); e != nil {
		return e
	}
	m, e := openMain(*state, cfg)
	if e != nil {
		return e
	}
	if *mode == "combined" {
		m.localGameRunning = &gameRunning
	}
	m.admissionRequired=*admissionLease
	ln, e := net.Listen("tcp", *listen)
	if e != nil {
		return e
	}
	defer ln.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m.startHeartbeat(ctx,5*time.Second)
	if *displayConfig != "" {
		d, err := openDisplay(m, *displayConfig)
		if err != nil { return err }
		defer d.close()
		d.start(ctx)
	}
	if *boardConfig != "" { board,err:=openBoard(m,*boardConfig);if err!=nil{return err};defer board.close();board.start() }
	srv := &http.Server{Handler: m.handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; _ = srv.Close() }()
	fmt.Println("P5_READY", ln.Addr().String(), "mode="+*mode)
	e = srv.Serve(ln)
	if errors.Is(e, http.ErrServerClosed) {
		return nil
	}
	return e
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "P5_ERROR", e)
		os.Exit(1)
	}
}
