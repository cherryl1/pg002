package config

import (
	"errors"
	"os"
)

type Config struct {
	MySQLDSN     string
	MaxOpenConns int
	Addr         string
}

func Load() (Config, error) {
	// 读取 MySQL 连接信息
	dsn := os.Getenv("MYSQL_DSN")

	// 检查配置是否存在
	if dsn == "" {
		return Config{}, errors.New("未设置 MYSQL_DSN 环境变量")
	}

	// 返回配置
	return Config{
		MySQLDSN:     dsn,
		MaxOpenConns: 10,
		Addr:         "127.0.0.1:8080",
	}, nil
}
