package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

type Service struct {
	Name          string    `json:"name"`
	Version       string    `json:"version"`
	ChangelogPath string    `json:"changelogPath"`
	LastUpdated   time.Time `json:"lastUpdated"`
}

type Config struct {
	Services []Service `json:"services"`
}

const DefaultConfigPath = "./services.json"

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	return nil
}

func (c *Config) GetService(name string) (*Service, error) {
	for i := range c.Services {
		if c.Services[i].Name == name {
			return &c.Services[i], nil
		}
	}
	return nil, errors.New("未找到服务: " + name)
}

func (c *Config) UpdateService(service *Service) error {
	for i := range c.Services {
		if c.Services[i].Name == service.Name {
			c.Services[i] = *service
			return nil
		}
	}
	return errors.New("未找到服务: " + service.Name)
}
