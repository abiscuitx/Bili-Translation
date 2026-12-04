package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"bili-trans/internal/config"
	"bili-trans/internal/launchd"
	"bili-trans/internal/proxy"
)

const usage = `Usage:
  bili-trans serve [--port 18080] [--concurrency 3]
  bili-trans service install|uninstall|status|restart|logs
  bili-trans config init|path
  bili-trans snippets [--json]
  bili-trans doctor`

var errDoctor = errors.New("one or more diagnostics failed")

func main() {
	if err := run(os.Args[1:]); err != nil {
		if !errors.Is(err, errDoctor) {
			fmt.Fprintln(os.Stderr, "bili-trans:", err)
		}
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Println(usage)
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := config.Path(home)
	manager := launchd.Manager{Home: home}
	switch args[0] {
	case "config":
		if len(args) != 2 || (args[1] != "path" && args[1] != "init") {
			return errors.New("usage: bili-trans config init|path")
		}
		if args[1] == "init" {
			if err := config.Init(path); err != nil {
				return err
			}
		}
		fmt.Println(path)
		return nil
	case "service":
		return service(manager, args[1:])
	case "serve":
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Println("Usage: bili-trans serve [--port 18080] [--concurrency 3]")
			return nil
		}
		cfg, err := config.Load(path)
		if err != nil {
			return err
		}
		return serve(cfg, args[1:])
	case "snippets", "doctor":
		asJSON := len(args) == 2 && args[0] == "snippets" && args[1] == "--json"
		if len(args) != 1 && !asJSON {
			return fmt.Errorf("unexpected arguments for %s", args[0])
		}
		cfg, err := config.Load(path)
		if err != nil {
			return err
		}
		if args[0] == "doctor" {
			return doctor(cfg, manager)
		}
		return printSnippets(connection(cfg), asJSON)
	default:
		return errors.New(usage)
	}
}

func serve(cfg config.Config, args []string) error {
	host, currentPort, _ := net.SplitHostPort(cfg.Listen)
	port, _ := strconv.Atoi(currentPort)
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	flags.IntVar(&port, "port", port, "local port")
	flags.IntVar(&cfg.MaxConcurrency, "concurrency", cfg.MaxConcurrency, "active requests (1–5)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("serve does not accept positional arguments")
	}
	cfg.Listen = net.JoinHostPort(host, strconv.Itoa(port))
	if err := cfg.Validate(); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{
		Handler: proxy.New(cfg), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10,
		ErrorLog: safeServerLogger(),
	}
	fmt.Printf("bili-trans %s listening on %s\n", proxy.Version, listener.Addr())
	result := make(chan error, 1)
	go func() { result <- srv.Serve(listener) }()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		stop()
		grace, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(grace); err != nil {
			_ = srv.Close()
		}
		fmt.Println("bili-trans stopped")
		return nil
	}
}

func service(manager launchd.Manager, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: bili-trans service install|uninstall|status|restart|logs")
	}
	switch args[0] {
	case "install":
		if err := manager.Install(); err != nil {
			return err
		}
		fmt.Println("Service installed and loaded.")
	case "uninstall":
		if err := manager.Uninstall(); err != nil {
			return err
		}
		fmt.Println("Service unloaded and uninstalled.")
	case "status":
		state, err := manager.Status()
		if err != nil {
			return err
		}
		fmt.Printf("Plist installed: %s\nJob loaded: %s\nProcess running: %s\n", yesNo(state.Installed), yesNo(state.Loaded), yesNo(state.Running))
	case "restart":
		if err := manager.Restart(); err != nil {
			return err
		}
		fmt.Println("Service restart requested.")
	case "logs":
		return manager.Logs(os.Stdout)
	default:
		return errors.New("usage: bili-trans service install|uninstall|status|restart|logs")
	}
	return nil
}
