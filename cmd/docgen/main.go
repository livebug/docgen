package main

import (
	"flag"
	"fmt"
	"os"

	"docgen/internal/cli"
	"docgen/internal/server"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		cli.Help(os.Stdout)
		return
	}

	if args[0] == "serve" {
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		port := fs.Int("port", 8787, "监听端口")
		if err := fs.Parse(args[1:]); err != nil {
			os.Exit(2)
		}
		if *port < 1 || *port > 65535 {
			fmt.Fprintln(os.Stderr, "无效端口")
			os.Exit(2)
		}
		if err := server.New().Run(*port); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(5)
		}
		return
	}

	os.Exit(cli.Run(args, os.Stdout, os.Stderr))
}
