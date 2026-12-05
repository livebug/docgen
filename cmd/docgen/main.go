package main

import (
	"flag"
	"fmt"
	"os"

	"docgen/internal/cli"
	"docgen/internal/server"
	"docgen/internal/store"
	"docgen/internal/version"
)

func isTerminal() bool {
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func defaultDataDir() string {
	if dir := os.Getenv("DOCGEN_DATA_DIR"); dir != "" {
		return dir
	}
	return "data"
}

func serve(port int, dataDir string) {
	st, err := store.Open(dataDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "打开数据目录失败:", err)
		os.Exit(5)
	}
	fmt.Printf("docgen %s · data: %s\n", version.Version, dataDir)
	if err := server.New(st).Run(port); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(5)
	}
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		if isTerminal() {
			serve(8787, defaultDataDir())
			return
		}
		cli.Help(os.Stdout)
		return
	}

	if args[0] == "serve" {
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		port := fs.Int("port", 8787, "监听端口")
		dataDir := fs.String("data-dir", defaultDataDir(), "数据目录")
		if err := fs.Parse(args[1:]); err != nil {
			os.Exit(2)
		}
		if *port < 1 || *port > 65535 {
			fmt.Fprintln(os.Stderr, "无效端口")
			os.Exit(2)
		}
		serve(*port, *dataDir)
		return
	}

	os.Exit(cli.Run(args, os.Stdout, os.Stderr))
}
