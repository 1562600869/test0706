package main

import (
	"flag"
	"fmt"
	"os"

	"version-tool/internal/commands"
	"version-tool/internal/config"
)

func main() {
	if len(os.Args) < 2 {
		commands.PrintUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "bump":
		runBump(os.Args[2:])
	case "changelog":
		runChangelog(os.Args[2:])
	case "status":
		runStatus(os.Args[2:])
	case "-h", "--help", "help":
		commands.PrintUsage()
	default:
		fmt.Printf("未知命令: %s\n\n", command)
		commands.PrintUsage()
		os.Exit(1)
	}
}

func runBump(args []string) {
	fs := flag.NewFlagSet("bump", flag.ExitOnError)
	service := fs.String("service", "", "服务名")
	bumpType := fs.String("type", "", "递增类型: patch, minor, major")
	configPath := fs.String("config", config.DefaultConfigPath, "配置文件路径")

	if err := fs.Parse(args); err != nil {
		fmt.Println(err)
		fs.Usage()
		os.Exit(1)
	}

	opts := commands.BumpOptions{
		Service:  *service,
		BumpType: *bumpType,
		Config:   *configPath,
	}

	if err := commands.RunBump(opts); err != nil {
		fmt.Printf("错误: %v\n", err)
		os.Exit(1)
	}
}

func runChangelog(args []string) {
	fs := flag.NewFlagSet("changelog", flag.ExitOnError)
	service := fs.String("service", "", "服务名")
	message := fs.String("message", "", "changelog消息")
	configPath := fs.String("config", config.DefaultConfigPath, "配置文件路径")

	if err := fs.Parse(args); err != nil {
		fmt.Println(err)
		fs.Usage()
		os.Exit(1)
	}

	opts := commands.ChangelogOptions{
		Service: *service,
		Message: *message,
		Config:  *configPath,
	}

	if err := commands.RunChangelog(opts); err != nil {
		fmt.Printf("错误: %v\n", err)
		os.Exit(1)
	}
}

func runStatus(args []string) {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	configPath := fs.String("config", config.DefaultConfigPath, "配置文件路径")

	if err := fs.Parse(args); err != nil {
		fmt.Println(err)
		fs.Usage()
		os.Exit(1)
	}

	opts := commands.StatusOptions{
		Config: *configPath,
	}

	if err := commands.RunStatus(opts); err != nil {
		fmt.Printf("错误: %v\n", err)
		os.Exit(1)
	}
}
