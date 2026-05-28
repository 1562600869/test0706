package commands

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"version-tool/internal/changelog"
	"version-tool/internal/config"
	"version-tool/internal/version"
)

type BumpOptions struct {
	Service  string
	BumpType string
	Config   string
}

type ChangelogOptions struct {
	Service string
	Message string
	Config  string
}

type StatusOptions struct {
	Config string
}

func RunBump(opts BumpOptions) error {
	if opts.Service == "" {
		return fmt.Errorf("必须指定服务名 (--service)")
	}
	if opts.BumpType == "" {
		return fmt.Errorf("必须指定版本递增类型 (--type)")
	}
	if !version.IsValidBumpType(opts.BumpType) {
		return fmt.Errorf("无效的版本递增类型: %s，应为 patch、minor 或 major", opts.BumpType)
	}

	cfg, err := config.Load(opts.Config)
	if err != nil {
		return err
	}

	service, err := cfg.GetService(opts.Service)
	if err != nil {
		return err
	}

	oldVersion := service.Version
	ver, err := version.Parse(oldVersion)
	if err != nil {
		return err
	}

	if err := ver.Bump(version.BumpType(opts.BumpType)); err != nil {
		return err
	}

	newVersion := ver.String()
	service.Version = newVersion
	service.LastUpdated = time.Now()

	if err := cfg.UpdateService(service); err != nil {
		return err
	}

	if err := cfg.Save(opts.Config); err != nil {
		return err
	}

	fmt.Printf("✓ %s 版本已更新: %s → %s\n", service.Name, oldVersion, newVersion)
	return nil
}

func RunChangelog(opts ChangelogOptions) error {
	if opts.Service == "" {
		return fmt.Errorf("必须指定服务名 (--service)")
	}
	if opts.Message == "" {
		return fmt.Errorf("必须指定changelog消息 (--message)")
	}

	cfg, err := config.Load(opts.Config)
	if err != nil {
		return err
	}

	service, err := cfg.GetService(opts.Service)
	if err != nil {
		return err
	}

	if err := changelog.AddEntry(service.ChangelogPath, service.Name, service.Version, opts.Message); err != nil {
		return err
	}

	service.LastUpdated = time.Now()
	if err := cfg.UpdateService(service); err != nil {
		return err
	}
	if err := cfg.Save(opts.Config); err != nil {
		return err
	}

	fmt.Printf("✓ %s changelog已追加: [%s] %s\n", service.Name, service.Version, opts.Message)
	return nil
}

func RunStatus(opts StatusOptions) error {
	cfg, err := config.Load(opts.Config)
	if err != nil {
		return err
	}

	if len(cfg.Services) == 0 {
		fmt.Println("未找到任何服务配置")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "服务名\t版本\t最后更新时间")
	fmt.Fprintln(w, "----\t----\t----------")

	for _, svc := range cfg.Services {
		lastUpdated := svc.LastUpdated.Format("2006-01-02 15:04:05")
		if svc.LastUpdated.IsZero() {
			lastUpdated = "从未更新"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", svc.Name, svc.Version, lastUpdated)
	}

	w.Flush()
	return nil
}

func PrintUsage() {
	fmt.Println("版本管理工具 - 管理微服务版本号和changelog")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  go run main.go <command> [options]")
	fmt.Println()
	fmt.Println("命令:")
	fmt.Println("  bump       递增版本号")
	fmt.Println("  changelog  追加changelog条目")
	fmt.Println("  status     显示所有服务状态")
	fmt.Println()
	fmt.Println("bump 选项:")
	fmt.Println("  --service string    服务名 (必需)")
	fmt.Println("  --type string       递增类型: patch, minor, major (必需)")
	fmt.Println("  --config string     配置文件路径 (默认: ./services.json)")
	fmt.Println()
	fmt.Println("changelog 选项:")
	fmt.Println("  --service string    服务名 (必需)")
	fmt.Println("  --message string    changelog消息 (必需)")
	fmt.Println("  --config string     配置文件路径 (默认: ./services.json)")
	fmt.Println()
	fmt.Println("status 选项:")
	fmt.Println("  --config string     配置文件路径 (默认: ./services.json)")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  go run main.go bump --service user-service --type minor")
	fmt.Println("  go run main.go changelog --service user-service --message '新增用户头像功能'")
	fmt.Println("  go run main.go status")
}
