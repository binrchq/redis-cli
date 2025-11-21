package redis

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// Terminal 终端接口，用于输入输出
type Terminal interface {
	io.Reader
	io.Writer
}

// Config Redis 连接配置
type Config struct {
	Host            string
	Port            int
	Password        string
	DB              int           // 数据库编号，默认 0
	DialTimeout     time.Duration // 拨号超时，默认 10s
	ReadTimeout     time.Duration // 读超时，默认 30s
	WriteTimeout    time.Duration // 写超时，默认 30s
	PoolSize        int           // 连接池大小，默认 10
	MinIdleConns    int           // 最小空闲连接，默认 2
	MaxRetries      int           // 最大重试次数，默认 3
	PoolTimeout     time.Duration // 连接池超时，默认 4s
	IdleTimeout     time.Duration // 空闲连接超时，默认 5min
	Username        string        // Redis 6.0+ 用户名
	TLSEnabled      bool          // 是否启用 TLS
	CustomParams    map[string]interface{} // 自定义参数
}

// CLI Redis 交互式命令行客户端
type CLI struct {
	term          Terminal
	config        *Config
	client        *redis.Client
	reader        *Reader
	currentDB     int  // 当前数据库编号
	timingEnabled bool // 是否启用计时
	serverInfo    ServerInfo
	inMulti       bool // 是否在 MULTI 事务中
	host          string
}

// ServerInfo Redis 服务器信息
type ServerInfo struct {
	Version       string
	Mode          string // standalone, sentinel, cluster
	Role          string // master, slave
	ConnectedClients int
	UsedMemory    string
	Uptime        int64
}

// NewCLI 创建新的 Redis CLI 实例（兼容旧接口）
func NewCLI(term Terminal, host string, port int, password string) *CLI {
	config := &Config{
		Host:         host,
		Port:         port,
		Password:     password,
		DB:           0,
		DialTimeout:  10 * time.Second,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		PoolSize:     10,
		MinIdleConns: 2,
		MaxRetries:   3,
		PoolTimeout:  4 * time.Second,
		IdleTimeout:  5 * time.Minute,
	}
	return NewCLIWithConfig(term, config)
}

// NewCLIWithConfig 使用配置创建 Redis CLI 实例
func NewCLIWithConfig(term Terminal, config *Config) *CLI {
	// 设置默认值
	if config.DialTimeout == 0 {
		config.DialTimeout = 10 * time.Second
	}
	if config.ReadTimeout == 0 {
		config.ReadTimeout = 30 * time.Second
	}
	if config.WriteTimeout == 0 {
		config.WriteTimeout = 30 * time.Second
	}
	if config.PoolSize == 0 {
		config.PoolSize = 10
	}
	if config.MinIdleConns == 0 {
		config.MinIdleConns = 2
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}
	if config.PoolTimeout == 0 {
		config.PoolTimeout = 4 * time.Second
	}
	if config.IdleTimeout == 0 {
		config.IdleTimeout = 5 * time.Minute
	}

	return &CLI{
		term:      term,
		config:    config,
		host:      config.Host,
		currentDB: config.DB,
		reader:    NewReader(term),
	}
}

// Connect 连接到 Redis
func (c *CLI) Connect() error {
	opts := &redis.Options{
		Addr:         fmt.Sprintf("%s:%d", c.config.Host, c.config.Port),
		Password:     c.config.Password,
		DB:           c.config.DB,
		DialTimeout:  c.config.DialTimeout,
		ReadTimeout:  c.config.ReadTimeout,
		WriteTimeout: c.config.WriteTimeout,
		PoolSize:     c.config.PoolSize,
		MinIdleConns: c.config.MinIdleConns,
		MaxRetries:   c.config.MaxRetries,
		PoolTimeout:  c.config.PoolTimeout,
		ConnMaxIdleTime: c.config.IdleTimeout,
	}

	// 添加可选参数
	if c.config.Username != "" {
		opts.Username = c.config.Username
	}
	if c.config.TLSEnabled {
		// 这里可以添加 TLS 配置
		// opts.TLSConfig = &tls.Config{...}
	}

	c.client = redis.NewClient(opts)

	ctx := context.Background()
	if _, err := c.client.Ping(ctx).Result(); err != nil {
		return err
	}

	// 获取服务器信息
	c.fetchServerInfo()

	// 显示欢迎信息
	c.showWelcome()

	return nil
}

// fetchServerInfo 获取服务器信息
func (c *CLI) fetchServerInfo() {
	ctx := context.Background()
	
	info, err := c.client.Info(ctx, "server", "replication", "clients", "memory").Result()
	if err == nil {
		c.parseServerInfo(info)
	}
}

// parseServerInfo 解析服务器信息
func (c *CLI) parseServerInfo(info string) {
	lines := strings.Split(info, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "redis_version:") {
			c.serverInfo.Version = strings.TrimPrefix(line, "redis_version:")
		} else if strings.HasPrefix(line, "redis_mode:") {
			c.serverInfo.Mode = strings.TrimPrefix(line, "redis_mode:")
		} else if strings.HasPrefix(line, "role:") {
			c.serverInfo.Role = strings.TrimPrefix(line, "role:")
		} else if strings.HasPrefix(line, "connected_clients:") {
			val := strings.TrimPrefix(line, "connected_clients:")
			c.serverInfo.ConnectedClients, _ = strconv.Atoi(val)
		} else if strings.HasPrefix(line, "used_memory_human:") {
			c.serverInfo.UsedMemory = strings.TrimPrefix(line, "used_memory_human:")
		} else if strings.HasPrefix(line, "uptime_in_seconds:") {
			val := strings.TrimPrefix(line, "uptime_in_seconds:")
			c.serverInfo.Uptime, _ = strconv.ParseInt(val, 10, 64)
		}
	}
}

// showWelcome 显示欢迎信息
func (c *CLI) showWelcome() {
	fmt.Fprintf(c.term, "redis-cli %s\n", c.serverInfo.Version)
	fmt.Fprintf(c.term, "Connected to %s:%d\n", c.config.Host, c.config.Port)
	fmt.Fprintf(c.term, "Redis mode: %s, Role: %s\n", c.serverInfo.Mode, c.serverInfo.Role)
	fmt.Fprintf(c.term, "\n")
}

// Start 启动交互式命令行
func (c *CLI) Start() error {
	for {
		prompt := c.getPrompt()
		fmt.Fprintf(c.term, prompt)
		
		line, err := c.reader.ReadLine()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 处理特殊命令
		if c.handleSpecialCommand(line) {
			if strings.ToLower(line) == "exit" || strings.ToLower(line) == "quit" {
				return nil
			}
			continue
		}

		// 执行 Redis 命令
		c.executeCommand(line)
	}
}

// getPrompt 获取提示符
func (c *CLI) getPrompt() string {
	if c.inMulti {
		return fmt.Sprintf("%s:%d(TX)> ", c.config.Host, c.currentDB)
	}
	return fmt.Sprintf("%s:%d> ", c.config.Host, c.currentDB)
}

// handleSpecialCommand 处理特殊命令
func (c *CLI) handleSpecialCommand(cmd string) bool {
	cmdLower := strings.ToLower(strings.TrimSpace(cmd))
	
	// Exit
	if cmdLower == "exit" || cmdLower == "quit" {
		fmt.Fprintf(c.term, "\n")
		return true
	}
	
	// Help
	if cmdLower == "help" {
		c.showHelp()
		return true
	}
	
	// Clear screen
	if cmdLower == "clear" || cmdLower == "cls" {
		fmt.Fprintf(c.term, "\033[2J\033[H")
		return true
	}
	
	// Timing toggle
	if cmdLower == "timing" {
		c.timingEnabled = !c.timingEnabled
		if c.timingEnabled {
			fmt.Fprintf(c.term, "Timing is on.\n")
		} else {
			fmt.Fprintf(c.term, "Timing is off.\n")
		}
		return true
	}
	
	// Connection info
	if cmdLower == "info connection" || cmdLower == "conninfo" {
		c.showConnectionInfo()
		return true
	}
	
	return false
}

// executeCommand 执行 Redis 命令
func (c *CLI) executeCommand(line string) {
	startTime := time.Now()
	
	// 解析命令和参数
	parts := c.parseCommand(line)
	if len(parts) == 0 {
		return
	}
	
	cmdUpper := strings.ToUpper(parts[0])
	
	// 特殊处理某些命令
	switch cmdUpper {
	case "SELECT":
		if len(parts) < 2 {
			fmt.Fprintf(c.term, "(error) ERR wrong number of arguments for 'select' command\n")
			return
		}
		db, err := strconv.Atoi(parts[1])
		if err != nil {
			fmt.Fprintf(c.term, "(error) ERR invalid DB index\n")
			return
		}
		c.handleSelect(db)
		return
		
	case "MULTI":
		c.inMulti = true
		fmt.Fprintf(c.term, "OK\n")
		return
		
	case "EXEC":
		c.inMulti = false
		// 继续执行正常的 EXEC 命令
		
	case "DISCARD":
		c.inMulti = false
		// 继续执行正常的 DISCARD 命令
		
	case "QUIT":
		fmt.Fprintf(c.term, "OK\n")
		return
		
	case "HELP":
		if len(parts) == 1 {
			c.showHelp()
		} else {
			c.showCommandHelp(parts[1])
		}
		return
	}
	
	// 转换为 interface{} 切片
	args := make([]interface{}, len(parts))
	for i, p := range parts {
		args[i] = p
	}
	
	// 执行命令
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	result := c.client.Do(ctx, args...)
	
	if result.Err() != nil {
		fmt.Fprintf(c.term, "(error) %v\n", result.Err())
	} else {
		val, _ := result.Result()
		c.printValue(val)
	}
	
	// 显示执行时间
	if c.timingEnabled {
		elapsed := time.Since(startTime).Seconds() * 1000
		fmt.Fprintf(c.term, "(%.2f ms)\n", elapsed)
	}
}

// parseCommand 解析命令行，支持引号
func (c *CLI) parseCommand(line string) []string {
	var parts []string
	var current strings.Builder
	inQuote := false
	quoteChar := rune(0)
	
	for i, char := range line {
		switch {
		case (char == '"' || char == '\'') && !inQuote:
			inQuote = true
			quoteChar = char
		case char == quoteChar && inQuote:
			inQuote = false
			quoteChar = 0
		case char == ' ' && !inQuote:
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
		case char == '\\' && inQuote && i+1 < len(line):
			// 处理转义字符
			next := rune(line[i+1])
			switch next {
			case 'n':
				current.WriteRune('\n')
			case 't':
				current.WriteRune('\t')
			case 'r':
				current.WriteRune('\r')
			case '\\':
				current.WriteRune('\\')
			case '"':
				current.WriteRune('"')
			case '\'':
				current.WriteRune('\'')
			default:
				current.WriteRune(char)
				current.WriteRune(next)
			}
			// Skip next character
			continue
		default:
			current.WriteRune(char)
		}
	}
	
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	
	return parts
}

// handleSelect 处理 SELECT 命令
func (c *CLI) handleSelect(db int) {
	ctx := context.Background()
	
	// 创建新的客户端连接到指定数据库（复用配置）
	opts := &redis.Options{
		Addr:         fmt.Sprintf("%s:%d", c.config.Host, c.config.Port),
		Password:     c.config.Password,
		DB:           db,
		DialTimeout:  c.config.DialTimeout,
		ReadTimeout:  c.config.ReadTimeout,
		WriteTimeout: c.config.WriteTimeout,
		PoolSize:     c.config.PoolSize,
		MinIdleConns: c.config.MinIdleConns,
		MaxRetries:   c.config.MaxRetries,
		PoolTimeout:  c.config.PoolTimeout,
		ConnMaxIdleTime: c.config.IdleTimeout,
	}
	
	if c.config.Username != "" {
		opts.Username = c.config.Username
	}
	
	newClient := redis.NewClient(opts)
	
	// 测试连接
	if _, err := newClient.Ping(ctx).Result(); err != nil {
		newClient.Close()
		fmt.Fprintf(c.term, "(error) ERR invalid DB index\n")
		return
	}
	
	// 关闭旧连接
	if c.client != nil {
		c.client.Close()
	}
	
	c.client = newClient
	c.currentDB = db
	c.config.DB = db
	fmt.Fprintf(c.term, "OK\n")
}

// printValue 打印 Redis 返回值
func (c *CLI) printValue(val interface{}) {
	switch v := val.(type) {
	case []interface{}:
		if len(v) == 0 {
			fmt.Fprintf(c.term, "(empty array)\n")
		} else {
			for i, item := range v {
				fmt.Fprintf(c.term, "%d) ", i+1)
				c.printSingleValue(item)
			}
		}
	default:
		c.printSingleValue(v)
	}
}

// printSingleValue 打印单个值
func (c *CLI) printSingleValue(val interface{}) {
	switch v := val.(type) {
	case string:
		if v == "OK" {
			fmt.Fprintf(c.term, "OK\n")
		} else if v == "QUEUED" {
			fmt.Fprintf(c.term, "QUEUED\n")
		} else if v == "" {
			fmt.Fprintf(c.term, "\"\"\n")
		} else {
			fmt.Fprintf(c.term, "\"%s\"\n", v)
		}
	case int64:
		fmt.Fprintf(c.term, "(integer) %d\n", v)
	case int:
		fmt.Fprintf(c.term, "(integer) %d\n", v)
	case float64:
		fmt.Fprintf(c.term, "\"%g\"\n", v)
	case []byte:
		fmt.Fprintf(c.term, "\"%s\"\n", string(v))
	case bool:
		if v {
			fmt.Fprintf(c.term, "(integer) 1\n")
		} else {
			fmt.Fprintf(c.term, "(integer) 0\n")
		}
	case nil:
		fmt.Fprintf(c.term, "(nil)\n")
	case []interface{}:
		if len(v) == 0 {
			fmt.Fprintf(c.term, "(empty array)\n")
		} else {
			for i, item := range v {
				fmt.Fprintf(c.term, "  %d) ", i+1)
				c.printSingleValue(item)
			}
		}
	default:
		fmt.Fprintf(c.term, "%v\n", v)
	}
}

// showHelp 显示帮助信息
func (c *CLI) showHelp() {
	help := `
redis-cli Help
==============

General Commands:
  help                    Show this help message
  help <command>          Show help for specific command
  exit, quit              Exit redis-cli
  clear, cls              Clear screen
  timing                  Toggle timing of commands
  conninfo                Show connection information

Redis Commands (by category):

String Commands:
  GET key                 Get the value of a key
  SET key value           Set the string value of a key
  MGET key [key ...]      Get values of multiple keys
  MSET key value [...]    Set multiple keys to multiple values
  INCR key                Increment integer value of key by one
  DECR key                Decrement integer value of key by one
  APPEND key value        Append a value to a key
  STRLEN key              Get the length of the value stored in a key

Hash Commands:
  HGET key field          Get the value of a hash field
  HSET key field value    Set the string value of a hash field
  HMGET key field [...]   Get values of multiple hash fields
  HMSET key field value   Set multiple hash fields to multiple values
  HGETALL key             Get all fields and values in a hash
  HDEL key field [...]    Delete one or more hash fields
  HKEYS key               Get all fields in a hash
  HVALS key               Get all values in a hash
  HLEN key                Get the number of fields in a hash

List Commands:
  LPUSH key value [...]   Prepend one or multiple values to a list
  RPUSH key value [...]   Append one or multiple values to a list
  LPOP key                Remove and get the first element in a list
  RPOP key                Remove and get the last element in a list
  LLEN key                Get the length of a list
  LRANGE key start stop   Get a range of elements from a list
  LINDEX key index        Get an element from a list by its index

Set Commands:
  SADD key member [...]   Add one or more members to a set
  SREM key member [...]   Remove one or more members from a set
  SMEMBERS key            Get all members in a set
  SISMEMBER key member    Determine if a given value is a member of a set
  SCARD key               Get the number of members in a set
  SUNION key [key ...]    Add multiple sets

Sorted Set Commands:
  ZADD key score member   Add one or more members to a sorted set
  ZRANGE key start stop   Return a range of members in a sorted set
  ZRANK key member        Determine the index of a member in a sorted set
  ZSCORE key member       Get the score of a member in a sorted set
  ZREM key member [...]   Remove one or more members from a sorted set
  ZCARD key               Get the number of members in a sorted set

Key Commands:
  DEL key [key ...]       Delete a key
  EXISTS key [key ...]    Determine if a key exists
  EXPIRE key seconds      Set a key's time to live in seconds
  TTL key                 Get the time to live for a key
  KEYS pattern            Find all keys matching the given pattern
  SCAN cursor [options]   Incrementally iterate over keys
  TYPE key                Determine the type stored at key
  RENAME key newkey       Rename a key
  DUMP key                Return a serialized version of the value

Server Commands:
  INFO [section]          Get information and statistics about the server
  DBSIZE                  Return the number of keys in the selected database
  FLUSHDB                 Remove all keys from the current database
  FLUSHALL                Remove all keys from all databases
  SAVE                    Synchronously save the dataset to disk
  BGSAVE                  Asynchronously save the dataset to disk
  CONFIG GET parameter    Get configuration parameters
  CONFIG SET parameter    Set configuration parameters
  CLIENT LIST             Get the list of client connections
  MONITOR                 Listen for all requests received by the server

Transaction Commands:
  MULTI                   Mark the start of a transaction block
  EXEC                    Execute all commands issued after MULTI
  DISCARD                 Discard all commands issued after MULTI
  WATCH key [key ...]     Watch keys for changes during a transaction

Connection Commands:
  SELECT index            Change the selected database
  PING                    Ping the server
  ECHO message            Echo the given string
  QUIT                    Close the connection

Pub/Sub Commands:
  PUBLISH channel message Post a message to a channel
  SUBSCRIBE channel [..]  Listen for messages published to channels
  PSUBSCRIBE pattern [..] Listen for messages on channels matching pattern

For more information, visit: https://redis.io/commands
`
	fmt.Fprintf(c.term, help)
}

// showCommandHelp 显示特定命令的帮助
func (c *CLI) showCommandHelp(command string) {
	cmdUpper := strings.ToUpper(command)
	
	helps := map[string]string{
		"GET":    "GET key - Get the value of a key",
		"SET":    "SET key value [EX seconds|PX milliseconds] [NX|XX] - Set the string value of a key",
		"DEL":    "DEL key [key ...] - Delete one or more keys",
		"EXISTS": "EXISTS key [key ...] - Determine if a key exists",
		"EXPIRE": "EXPIRE key seconds - Set a key's time to live in seconds",
		"TTL":    "TTL key - Get the time to live for a key in seconds",
		"KEYS":   "KEYS pattern - Find all keys matching the given pattern",
		"SCAN":   "SCAN cursor [MATCH pattern] [COUNT count] - Incrementally iterate the keys space",
		"TYPE":   "TYPE key - Determine the type stored at key",
		"INFO":   "INFO [section] - Get information and statistics about the server",
		"SELECT": "SELECT index - Change the selected database for the current connection",
		"PING":   "PING [message] - Ping the server",
		"DBSIZE": "DBSIZE - Return the number of keys in the selected database",
		"MULTI":  "MULTI - Mark the start of a transaction block",
		"EXEC":   "EXEC - Execute all commands issued after MULTI",
	}
	
	if help, ok := helps[cmdUpper]; ok {
		fmt.Fprintf(c.term, "%s\n\n", help)
	} else {
		fmt.Fprintf(c.term, "No help available for command: %s\n", command)
		fmt.Fprintf(c.term, "Visit https://redis.io/commands/%s for documentation\n\n", strings.ToLower(command))
	}
}

// showConnectionInfo 显示连接信息
func (c *CLI) showConnectionInfo() {
	fmt.Fprintf(c.term, "Connected to: %s:%d\n", c.config.Host, c.config.Port)
	fmt.Fprintf(c.term, "Database: %d\n", c.currentDB)
	fmt.Fprintf(c.term, "Redis version: %s\n", c.serverInfo.Version)
	fmt.Fprintf(c.term, "Mode: %s\n", c.serverInfo.Mode)
	fmt.Fprintf(c.term, "Role: %s\n", c.serverInfo.Role)
	fmt.Fprintf(c.term, "Connected clients: %d\n", c.serverInfo.ConnectedClients)
	fmt.Fprintf(c.term, "Used memory: %s\n", c.serverInfo.UsedMemory)
	
	days := c.serverInfo.Uptime / 86400
	hours := (c.serverInfo.Uptime % 86400) / 3600
	mins := (c.serverInfo.Uptime % 3600) / 60
	secs := c.serverInfo.Uptime % 60
	fmt.Fprintf(c.term, "Uptime: %d days %d hours %d minutes %d seconds\n", days, hours, mins, secs)
	fmt.Fprintf(c.term, "\n")
}

// Close 关闭 Redis 连接
func (c *CLI) Close() error {
	if c.client != nil {
		return c.client.Close()
	}
	return nil
}
