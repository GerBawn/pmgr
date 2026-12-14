package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/gerbawn/pmgr/internal/config"
	"github.com/gerbawn/pmgr/internal/manager"
	"github.com/gerbawn/pmgr/internal/watch"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	_ = config.EnsureDirs()
	m := manager.New()
	cmd := os.Args[1]
	args := os.Args[2:]

	var err error
	switch cmd {
	case "help", "-h", "--help":
		usage()
	case "add":
		if len(args) < 1 {
			fatal("usage: pmgr add <dir>")
		}
		entry, e := m.Add(args[0])
		err = e
		if err == nil {
			fmt.Printf("added %s (%s)\n", entry.Name, entry.Path)
		}
	case "list", "ls":
		err = cmdList(m)
	case "status":
		err = cmdStatus(m, args)
	case "start":
		err = cmdAction(m, "start", args)
	case "stop":
		err = cmdAction(m, "stop", args)
	case "restart":
		err = cmdAction(m, "restart", args)
	case "autostart":
		err = cmdAutostart(m, args)
	case "watch":
		fmt.Println("pmgr watch: crash restart loop running")
		watch.Loop(m, 2*time.Second, func(s string) { fmt.Println(s) })
	case "boot":
		logs := m.AutostartAll()
		for _, l := range logs {
			fmt.Println(l)
		}
		if len(args) > 0 && args[0] == "--watch" {
			fmt.Println("pmgr boot: entering watch")
			watch.Loop(m, 2*time.Second, func(s string) { fmt.Println(s) })
		}
	case "json":
		err = cmdJSON(m)
	default:
		fatal("unknown command: " + cmd)
	}
	if err != nil {
		fatal(err.Error())
	}
}

func cmdList(m *manager.Manager) error {
	views, err := m.Discover()
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "PROJECT\tSERVICE\tSTATUS\tPORT\tSOURCE\tAUTOSTART\tPID")
	for _, pv := range views {
		if len(pv.Services) == 0 {
			fmt.Fprintf(w, "%s\t-\t(no services)\t\t%s\t\t\n", pv.Name, pv.Source)
			continue
		}
		for _, s := range pv.Services {
			port := ""
			if s.Port > 0 {
				port = fmt.Sprintf("%d", s.Port)
			}
			auto := "no"
			if s.Autostart {
				auto = "yes"
			}
			pid := ""
			if s.Status.PID > 0 && (s.Status.Kind == "running" || s.Status.Kind == "port_not_listening" || s.Status.Kind == "port_occupied") {
				pid = fmt.Sprintf("%d", s.Status.PID)
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
				pv.Name, s.Service, s.Status.Kind.ZH(), port, s.Source, auto, pid)
		}
	}
	return w.Flush()
}

func cmdStatus(m *manager.Manager, args []string) error {
	if len(args) == 0 {
		return cmdList(m)
	}
	proj, svc := manager.ParseTarget(args[0])
	if svc == "" {
		pv, err := m.FindProject(proj)
		if err != nil {
			return err
		}
		if len(pv.Services) != 1 {
			return printProject(pv)
		}
	}
	sv, err := m.FindService(proj, svc)
	if err != nil {
		return err
	}
	fmt.Printf("project:\t%s\n", sv.ProjectName)
	fmt.Printf("path:\t%s\n", sv.ProjectPath)
	fmt.Printf("service:\t%s\n", sv.Service)
	fmt.Printf("status:\t%s\n", sv.Status.Kind.ZH())
	fmt.Printf("source:\t%s\n", sv.Source)
	fmt.Printf("port:\t%d\n", sv.Port)
	fmt.Printf("pid:\t%d\n", sv.Status.PID)
	fmt.Printf("autostart:\t%v\n", sv.Autostart)
	fmt.Printf("command:\t%s\n", sv.Command)
	if sv.Status.Message != "" {
		fmt.Printf("message:\t%s\n", sv.Status.Message)
	}
	return nil
}

func printProject(pv *manager.ProjectView) error {
	fmt.Printf("project:\t%s\n", pv.Name)
	fmt.Printf("path:\t%s\n", pv.Path)
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "SERVICE\tSTATUS\tPORT\tSOURCE\tAUTOSTART\tPID")
	for _, s := range pv.Services {
		port := ""
		if s.Port > 0 {
			port = fmt.Sprintf("%d", s.Port)
		}
		auto := "no"
		if s.Autostart {
			auto = "yes"
		}
		pid := ""
		if s.Status.PID > 0 {
			pid = fmt.Sprintf("%d", s.Status.PID)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", s.Service, s.Status.Kind.ZH(), port, s.Source, auto, pid)
	}
	return w.Flush()
}

func cmdAction(m *manager.Manager, action string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: pmgr %s <project[/service]>", action)
	}
	proj, svc := manager.ParseTarget(args[0])
	switch action {
	case "start":
		return m.Start(proj, svc)
	case "stop":
		return m.Stop(proj, svc)
	case "restart":
		return m.Restart(proj, svc)
	}
	return nil
}

func cmdAutostart(m *manager.Manager, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: pmgr autostart <project/service> <on|off>")
	}
	proj, svc := manager.ParseTarget(args[0])
	if svc == "" {
		return fmt.Errorf("specify project/service")
	}
	on := args[1] == "on" || args[1] == "true" || args[1] == "1"
	if args[1] == "off" || args[1] == "false" || args[1] == "0" {
		on = false
	}
	return m.SetAutostart(proj, svc, on)
}

func cmdJSON(m *manager.Manager) error {
	views, err := m.Discover()
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(views)
}

func usage() {
	exe := filepath.Base(os.Args[0])
	msg := strings.ReplaceAll(strings.TrimSpace(usageText), "%s", exe)
	fmt.Fprintln(os.Stderr, msg)
}

const usageText = "pmgr - local project manager\n\n" +
	"Usage:\n" +
	"  %s add <dir>\n" +
	"  %s list\n" +
	"  %s status [project[/service]]\n" +
	"  %s start <project[/service]>\n" +
	"  %s stop <project[/service]>\n" +
	"  %s restart <project[/service]>\n" +
	"  %s autostart <project/service> <on|off>\n" +
	"  %s boot [--watch]\n" +
	"  %s watch\n" +
	"  %s json\n\n" +
	"Env:\n" +
	"  PMGR_HOME   data dir, default ~/.pmgr"

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, "pmgr:", msg)
	os.Exit(1)
}
