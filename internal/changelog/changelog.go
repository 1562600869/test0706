package changelog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func AddEntry(changelogPath, serviceName, version, message string) error {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	entry := fmt.Sprintf("## [%s] - %s\n- %s\n\n", version, timestamp, message)

	dir := filepath.Dir(changelogPath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("目录不存在: %s，请先创建该目录或检查配置文件中的 changelogPath", dir)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	if _, err := os.Stat(changelogPath); os.IsNotExist(err) {
		header := fmt.Sprintf("# Changelog - %s\n\n", serviceName)
		if err := os.WriteFile(changelogPath, []byte(header+entry), 0644); err != nil {
			return fmt.Errorf("创建changelog文件失败: %w", err)
		}
		return nil
	}

	content, err := os.ReadFile(changelogPath)
	if err != nil {
		return fmt.Errorf("读取changelog文件失败: %w", err)
	}

	contentStr := string(content)
	lines := strings.SplitN(contentStr, "\n", 3)

	if len(lines) < 2 {
		contentStr = strings.TrimSpace(contentStr) + "\n\n" + entry
	} else {
		header := lines[0] + "\n\n"
		rest := ""
		if len(lines) >= 3 {
			rest = lines[2]
		}
		contentStr = header + entry + rest
	}

	if err := os.WriteFile(changelogPath, []byte(contentStr), 0644); err != nil {
		return fmt.Errorf("写入changelog文件失败: %w", err)
	}

	return nil
}
