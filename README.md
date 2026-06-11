# DL/T 645-2007

[![Go Reference](https://pkg.go.dev/badge/github.com/wjffsx/DLT645-2007.svg)](https://pkg.go.dev/github.com/wjffsx/DLT645-2007)
[![Go Version](https://img.shields.io/github/go-mod/go-version/wjffsx/DLT645-2007)](https://golang.org/dl/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

DL/T 645-2007 是中国电力行业多功能电能表通信协议的 Go 语言实现。该库提供了完整的协议栈，包括帧编解码、数据标识符注册表、业务功能封装和串口传输层。

## 特性

- **协议帧编解码** — 帧构建、解析、校验和计算，支持加密/解密（加 0x33 算法）
- **多功能 Client** — 支持读数据、写数据、冻结、广播校时、地址发现、批量读取等全部 14 种控制码操作，内置重试机制、超时控制和通信统计
- **数据标识符注册表** — 涵盖电能、需量、变量、冻结数据、事件、参数、负荷记录 7 大类别，数百个预定义标识符
- **业务功能封装** — 需量读取、事件读取、冻结数据读取、负荷记录读取、地址自动发现、时间同步、历史数据同步（支持断点续传和进度报告）
- **编码解码** — BCD 编解码（基于预计算查找表，零分配解析）、日期时间解析、带符号位的数值解析、状态字位解析
- **串口传输层** — 基于 `go.bug.st/serial`，支持配置波特率、数据位、校验位、停止位、超时
- **丰富测试** — 全量单元测试覆盖

## 安装

```bash
go get github.com/wjffsx/DLT645-2007
```

要求 Go 1.26.2 或更高版本。

## 快速开始

### 读取电能表数据

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/wjffsx/DLT645-2007"
    "github.com/wjffsx/DLT645-2007/transport"
)

func main() {
    // 创建串口传输层
    cfg := transport.DefaultSerialConfig()
    cfg.PortName = "COM1"
    tp, err := transport.NewSerial(cfg)
    if err != nil {
        log.Fatal(err)
    }

    // 创建客户端并打开连接
    client := dlt645.NewClient(tp,
        dlt645.WithTimeout(5*time.Second),
        dlt645.WithRetryCount(3),
    )

    if err := tp.Open(); err != nil {
        log.Fatal(err)
    }
    defer tp.Close()
    defer client.Close()

    ctx := context.Background()

    // 读取正向有功电能 (DI: 00010000)
    data, err := client.ReadData(ctx, "000000000001", "00010000")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("电能数据: % X\n", data)
}
```

### 使用模拟传输层进行测试

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/wjffsx/DLT645-2007"
    "github.com/wjffsx/DLT645-2007/transport"
)

func main() {
    mock := transport.NewMockTransport()
    client := dlt645.NewClient(mock)

    if err := mock.Open(); err != nil {
        log.Fatal(err)
    }
    defer mock.Close()

    // 设置模拟响应: 地址000000000001 + 控制码0x81(读数据响应) + DI(00010000) + 数据(00 00 12 34)
    resp := dlt645.BuildFrame("000000000001", 0x81, []byte{0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x12, 0x34})
    mock.SetResponse(resp)

    ctx := context.Background()
    data, err := client.ReadData(ctx, "000000000001", "00010000")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("模拟读取结果: % X\n", data)
}
```

## 项目结构

```
├── .github/workflows/   # CI 配置
├── docs/                # 标准文档（PDF）
├── transport/
│   ├── serial.go        # 串口传输层实现
│   ├── transport.go     # 串口配置
│   └── mock.go          # 模拟传输层（用于测试）
├── encoding/
│   ├── bcd.go           # BCD 编解码
│   ├── datetime.go      # 日期时间解析
│   ├── status.go        # 状态字解析
│   └── value.go         # 数值解析（含符号位）
├── identifier/
│   ├── identifier.go    # 数据标识符注册表
│   ├── energy.go        # 电能标识符
│   ├── demand.go        # 需量标识符
│   ├── variable.go      # 变量标识符
│   ├── freeze.go        # 冻结标识符
│   ├── event.go         # 事件标识符
│   ├── parameter.go     # 参数标识符
│   └── profile.go       # 负荷记录标识符
├── demand/
│   └── reader.go        # 需量数据读取
├── event/
│   └── reader.go        # 事件数据读取
├── freeze/
│   ├── reader.go        # 冻结数据读取
│   └── parser.go        # 冻结数据解析
├── profile/
│   ├── reader.go        # 负荷记录读取
│   └── scheme.go        # 负荷记录方案定义
├── sync/
│   ├── service.go       # 历史数据同步服务
│   └── checkpoint.go    # 同步检查点
├── timesync/
│   └── timesync.go      # 时间同步服务
├── discovery/
│   └── discovery.go     # 电表地址发现
├── frame.go             # 协议帧编解码
├── control.go           # 控制码定义
├── address.go           # 地址 BCD 编码转换
├── client.go            # 协议客户端
├── errors.go            # 错误定义
├── transport.go         # Transport 接口
└── doc.go               # 包文档
```

## 文档

- [DL/T 645-2007 多功能电能表通信协议](docs/DLT645-2007%20%E5%A4%9A%E5%8A%9F%E8%83%BD%E7%94%B5%E8%83%BD%E8%A1%A8%E9%80%9A%E4%BF%A1%E5%8D%8F%E8%AE%AE.pdf)
- [DL/T 1490—2024 智能电能表功能规范](docs/DL%2FT+1490%E2%80%942024%2B%E6%99%BA%E8%83%BD%E7%94%B5%E8%83%BD%E8%A1%A8%E5%8A%9F%E8%83%BD%E8%A7%84%E8%8C%83.pdf)
- [DL/T 1491—2024 智能电能表信息交换安全认证技术规范](docs/DL%2FT+1491%E2%80%942024%2B%E6%99%BA%E8%83%BD%E7%94%B5%E8%83%BD%E8%A1%A8%E4%BF%A1%E6%81%AF%E4%BA%A4%E6%8D%A2%E5%AE%89%E5%85%A8%E8%AE%A4%E8%AF%81%E6%8A%80%E6%9C%AF%E8%A7%84%E8%8C%83.pdf)
- [Go 包文档](https://pkg.go.dev/github.com/wjffsx/DLT645-2007)

## 许可证

本项目采用 [MIT 许可证](LICENSE)。
