package main

import (
	"fmt"
	"log"
	"os"
	"time"

	rediscli "binrc.com/dbcli/redis-cli"
)

type Terminal struct {
	*os.File
}

func (t *Terminal) Read(p []byte) (n int, error) {
	return os.Stdin.Read(p)
}

func (t *Terminal) Write(p []byte) (n int, error) {
	return os.Stdout.Write(p)
}

func main() {
	term := &Terminal{os.Stdout}

	config := &rediscli.Config{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0, // 数据库编号

		// 超时配置
		DialTimeout:  15 * time.Second, // 拨号超时
		ReadTimeout:  60 * time.Second, // 读超时
		WriteTimeout: 60 * time.Second, // 写超时

		// 连接池配置
		PoolSize:     20,              // 连接池大小
		MinIdleConns: 5,               // 最小空闲连接
		MaxRetries:   5,               // 最大重试次数
		PoolTimeout:  5 * time.Second, // 连接池超时
		IdleTimeout:  10 * time.Minute, // 空闲连接超时

		// Redis 6.0+ 用户名认证
		// Username: "default",

		// TLS 配置
		// TLSEnabled: true,
	}

	cli := rediscli.NewCLIWithConfig(term, config)

	if err := cli.Connect(); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer cli.Close()

	fmt.Println("Connected with custom config!")

	if err := cli.Start(); err != nil {
		log.Fatalf("CLI error: %v", err)
	}
}


