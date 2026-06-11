package main

import (
	"context"
	"fmt"
	"log"

	"github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/transport"
)

func main() {
	// 使用模拟传输层，无需真实串口设备即可测试
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)

	if err := mock.Open(); err != nil {
		log.Fatal(err)
	}
	defer mock.Close()
	defer client.Close()

	ctx := context.Background()
	addr := "000000000001"

	// 模拟电能数据响应: DI(00010000) + 数据(00 00 12 34)
	resp := dlt645.BuildFrame(addr, 0x81, []byte{0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x12, 0x34})
	mock.SetResponse(resp)

	data, err := client.ReadData(ctx, addr, "00010000")
	if err != nil {
		log.Fatalf("读取失败: %v", err)
	}

	fmt.Printf("正向有功电能数据: % X\n", data)
	fmt.Println("模拟传输测试通过!")
}
