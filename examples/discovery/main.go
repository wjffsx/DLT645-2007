package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/discovery"
	"github.com/wjffsx/DLT645-2007/transport"
)

func main() {
	// 创建串口传输层
	cfg := transport.DefaultSerialConfig()
	cfg.PortName = "COM1" // 根据实际情况修改

	tp, err := transport.NewSerial(cfg)
	if err != nil {
		log.Fatalf("创建串口传输层失败: %v", err)
	}

	client := dlt645.NewClient(tp,
		dlt645.WithTimeout(3*time.Second),
		dlt645.WithRetryCount(1),
	)

	if err := tp.Open(); err != nil {
		log.Fatalf("打开串口失败: %v", err)
	}
	defer tp.Close()
	defer client.Close()

	ctx := context.Background()

	// 方法1: 单表直接发现
	discoverer := discovery.NewDiscoverer(client)
	addrs, err := discoverer.Discover(ctx)
	if err != nil {
		log.Printf("直接发现失败（单表总线请忽略此错误）: %v", err)
	} else {
		fmt.Printf("发现电表地址: %v\n", addrs)
	}

	// 方法2: 扫描指定地址范围
	// 注意: 扫描范围大会很慢，每个无响应的地址会等待超时
	startAddr := "000000000001"
	endAddr := "000000000010"
	fmt.Printf("扫描地址范围 [%s, %s]...\n", startAddr, endAddr)

	addrs, err = discoverer.DiscoverAll(ctx, startAddr, endAddr)
	if err != nil {
		log.Printf("范围扫描失败: %v", err)
	} else {
		fmt.Printf("发现 %d 个电表:\n", len(addrs))
		for i, a := range addrs {
			fmt.Printf("  %d. %s\n", i+1, a)
		}
	}
}
