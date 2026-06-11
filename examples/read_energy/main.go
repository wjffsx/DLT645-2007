package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/transport"
)

func main() {
	// 创建串口配置（默认: 2400波特率, 偶校验, 8数据位, 1停止位）
	cfg := transport.DefaultSerialConfig()
	cfg.PortName = "COM1" // 根据实际情况修改

	tp, err := transport.NewSerial(cfg)
	if err != nil {
		log.Fatalf("创建串口传输层失败: %v", err)
	}

	// 创建 DLT645 客户端，配置超时和重试
	client := dlt645.NewClient(tp,
		dlt645.WithTimeout(5*time.Second),
		dlt645.WithRetryCount(2),
	)

	if err := tp.Open(); err != nil {
		log.Fatalf("打开串口失败: %v", err)
	}
	defer tp.Close()
	defer client.Close()

	ctx := context.Background()
	addr := "000000000001" // 电表地址，12位BCD

	// 定义要读取的数据标识符
	dis := map[string]string{
		"正向有功总电能": "00010000",
		"正向无功总电能": "00020000",
		"A相电压":   "02010100",
		"A相电流":   "02020100",
		"有功功率":   "02030000",
		"功率因数":   "02050000",
		"电网频率":   "02060000",
	}

	fmt.Printf("电表地址: %s\n", addr)
	fmt.Println("---")

	for name, di := range dis {
		data, err := client.ReadData(ctx, addr, di)
		if err != nil {
			fmt.Printf("[%s] %s: 读取失败: %v\n", di, name, err)
			continue
		}
		fmt.Printf("[%s] %s: %s\n", di, name, hex.EncodeToString(data))
	}

	// 打印通信统计
	stats := client.Stats()
	fmt.Println("---")
	fmt.Printf("通信统计 - 总请求: %d, 成功: %d, 失败: %d, 超时: %d, 平均延迟: %v\n",
		stats.TotalRequests, stats.SuccessRequests, stats.FailedRequests,
		stats.TimeoutRequests, stats.AvgLatency)
}
