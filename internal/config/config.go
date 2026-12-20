package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ListenAddress            string `yaml:"listen_address"`
	LogPath                  string `yaml:"log_path"`
	APIAddress               string `yaml:"api_address"`
	SSHPort                  int    `yaml:"ssh_port"`
	HTTPPort                 int    `yaml:"http_port"`
	FTPPort                  int    `yaml:"ftp_port"`
	TelnetPort               int    `yaml:"telnet_port"`
	MySQLPort                int    `yaml:"mysql_port"`
	MaxConnections           int    `yaml:"max_connections"`
	ConnectionTimeoutSeconds int    `yaml:"connection_timeout_seconds"`
	LogLevel                 string `yaml:"log_level"`
}

func Load(path string) (Config, error) {
	cfg := Config{
		ListenAddress: "0.0.0.0", APIAddress: "127.0.0.1:8081",
		LogPath: "logs/honeypot.log",
		SSHPort: 2222, HTTPPort: 8080, FTPPort: 2121, TelnetPort: 2323, MySQLPort: 33060,
		MaxConnections: 200, ConnectionTimeoutSeconds: 30, LogLevel: "info",
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}
