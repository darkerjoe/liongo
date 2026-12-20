// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: liongo CLI
// +----------------------------------------------------------------------

package main

import (
	"flag"
	"fmt"
	"os"

	cfgpkg "github.com/darkerjoe/liongo/v8/internal/config"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "config:init":
		configInit(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func configInit(args []string) {
	flags := flag.NewFlagSet("config:init", flag.ExitOnError)
	dir := flags.String("dir", "configs", "configuration directory")
	force := flags.Bool("force", false, "overwrite existing files")
	_ = flags.Parse(args)

	if err := cfgpkg.WriteTemplates(*dir, *force); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("config templates written to %s\n", *dir)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: liongo config:init [-dir configs] [-force]")
}
