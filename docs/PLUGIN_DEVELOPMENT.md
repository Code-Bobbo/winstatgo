# WinStatGo 插件开发指南

本文档介绍如何为 WinStatGo 开发插件。

## 概述

WinStatGo 采用基于 gRPC 的插件系统，插件作为独立进程运行，通过 gRPC 与主程序通信。这种架构的优势：

- **隔离性** - 插件崩溃不会影响主程序
- **灵活性** - 插件可用任何支持 gRPC 的语言编写
- **安全性** - 插件运行在独立的进程空间

## 插件架构

```
┌─────────────────┐     gRPC      ┌─────────────────┐
│   WinStatGo     │◄────────────►│   Plugin 进程   │
│    主程序       │               │  (Go/Python/等) │
└─────────────────┘               └─────────────────┘
```

## 开发环境准备

### 依赖安装

```bash
# 安装 Protocol Buffers 编译器
# Windows: 从 https://github.com/protocolbuffers/protobuf/releases 下载

# 安装 Go 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

## 协议定义

插件需要实现以下 gRPC 服务（定义在 `pkg/api/plugin.proto`）：

```protobuf
syntax = "proto3";

package winstatgo;

option go_package = "github.com/code-bobbo/winstatgo/pkg/api";

// 插件信息
message PluginInfo {
    string name = 1;           // 插件名称
    string version = 2;        // 插件版本
    string author = 3;         // 作者
    string description = 4;    // 描述
}

// 数据项
message DataItem {
    string name = 1;           // 指标名称
    string value = 2;          // 指标值
    string unit = 3;           // 单位
    string display_name = 4;   // 显示名称
}

// 数据请求
message DataRequest {
    int64 timestamp = 1;       // 请求时间戳
}

// 数据响应
message DataResponse {
    repeated DataItem items = 1;  // 数据项列表
}

// 配置
message Config {
    map<string, string> settings = 1;  // 配置项
}

// 空消息
message Empty {}

// 插件服务
service Plugin {
    // 获取插件信息
    rpc GetInfo(Empty) returns (PluginInfo);

    // 获取监控数据
    rpc GetData(DataRequest) returns (DataResponse);

    // 配置变更通知
    rpc OnConfigChange(Config) returns (Empty);

    // 插件启用
    rpc OnEnable(Empty) returns (Empty);

    // 插件禁用
    rpc OnDisable(Empty) returns (Empty);
}
```

## Go 插件示例

### 1. 创建项目结构

```
my-plugin/
├── main.go
├── go.mod
└── plugin.proto
```

### 2. 生成 Go 代码

```bash
protoc --go_out=. --go-grpc_out=. plugin.proto
```

### 3. 实现插件

```go
package main

import (
    "context"
    "log"
    "net"
    "os"
    "os/signal"
    "syscall"

    pb "github.com/code-bobbo/winstatgo/pkg/api"
    "google.golang.org/grpc"
)

type MyPlugin struct {
    pb.UnimplementedPluginServer
}

func (p *MyPlugin) GetInfo(ctx context.Context, req *pb.Empty) (*pb.PluginInfo, error) {
    return &pb.PluginInfo{
        Name:        "my-plugin",
        Version:     "1.0.0",
        Author:      "Your Name",
        Description: "A sample plugin for WinStatGo",
    }, nil
}

func (p *MyPlugin) GetData(ctx context.Context, req *pb.DataRequest) (*pb.DataResponse, error) {
    // 这里实现你的数据采集逻辑
    return &pb.DataResponse{
        Items: []*pb.DataItem{
            {
                Name:        "custom_metric",
                Value:       "42",
                Unit:        "units",
                DisplayName: "自定义指标",
            },
        },
    }, nil
}

func (p *MyPlugin) OnConfigChange(ctx context.Context, cfg *pb.Config) (*pb.Empty, error) {
    // 处理配置变更
    return &pb.Empty{}, nil
}

func (p *MyPlugin) OnEnable(ctx context.Context, req *pb.Empty) (*pb.Empty, error) {
    log.Println("Plugin enabled")
    return &pb.Empty{}, nil
}

func (p *MyPlugin) OnDisable(ctx context.Context, req *pb.Empty) (*pb.Empty, error) {
    log.Println("Plugin disabled")
    return &pb.Empty{}, nil
}

func main() {
    // 从环境变量获取端口
    port := os.Getenv("WINSTATGO_PLUGIN_PORT")
    if port == "" {
        port = "50051"
    }

    lis, err := net.Listen("tcp", ":"+port)
    if err != nil {
        log.Fatalf("Failed to listen: %v", err)
    }

    grpcServer := grpc.NewServer()
    pb.RegisterPluginServer(grpcServer, &MyPlugin{})

    log.Printf("Plugin server started on port %s", port)

    // 优雅关闭
    go func() {
        sigCh := make(chan os.Signal, 1)
        signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
        <-sigCh
        grpcServer.GracefulStop()
    }()

    if err := grpcServer.Serve(lis); err != nil {
        log.Fatalf("Failed to serve: %v", err)
    }
}
```

### 4. 编译插件

```bash
go build -o my-plugin.exe
```

## Python 插件示例

### 1. 安装依赖

```bash
pip install grpcio grpcio-tools
```

### 2. 生成 Python 代码

```bash
python -m grpc_tools.protoc -I. --python_out=. --grpc_python_out=. plugin.proto
```

### 3. 实现插件

```python
import grpc
from concurrent import futures
import plugin_pb2
import plugin_pb2_grpc
import os

class MyPlugin(plugin_pb2_grpc.PluginServicer):
    def GetInfo(self, request, context):
        return plugin_pb2.PluginInfo(
            name="my-python-plugin",
            version="1.0.0",
            author="Your Name",
            description="A Python plugin for WinStatGo"
        )

    def GetData(self, request, context):
        # 实现数据采集逻辑
        return plugin_pb2.DataResponse(items=[
            plugin_pb2.DataItem(
                name="python_metric",
                value="100",
                unit="ms",
                display_name="Python指标"
            )
        ])

    def OnConfigChange(self, request, context):
        return plugin_pb2.Empty()

    def OnEnable(self, request, context):
        print("Plugin enabled")
        return plugin_pb2.Empty()

    def OnDisable(self, request, context):
        print("Plugin disabled")
        return plugin_pb2.Empty()

def serve():
    port = os.environ.get('WINSTATGO_PLUGIN_PORT', '50051')
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=10))
    plugin_pb2_grpc.add_PluginServicer_to_server(MyPlugin(), server)
    server.add_insecure_port(f'[::]:{port}')
    print(f"Plugin server started on port {port}")
    server.start()
    server.wait_for_termination()

if __name__ == '__main__':
    serve()
```

## 插件配置

### 插件清单文件

每个插件需要提供一个 `plugin.json` 清单文件：

```json
{
    "name": "my-plugin",
    "version": "1.0.0",
    "author": "Your Name",
    "description": "A sample plugin",
    "executable": "my-plugin.exe",
    "settings": {
        "interval": {
            "type": "number",
            "default": 1000,
            "description": "更新间隔(毫秒)"
        },
        "enabled": {
            "type": "boolean",
            "default": true,
            "description": "是否启用"
        }
    }
}
```

### 安装插件

将插件文件放入 WinStatGo 的 `plugins` 目录：

```
WinStatGo/
├── winstatgo.exe
├── config.ini
└── plugins/
    └── my-plugin/
        ├── plugin.json
        └── my-plugin.exe
```

## 调试插件

### 启用调试日志

```bash
# 设置环境变量启用调试模式
set WINSTATGO_DEBUG=1
winstatgo.exe
```

### 手动测试插件

```bash
# 启动插件
set WINSTATGO_PLUGIN_PORT=50051
my-plugin.exe

# 使用 grpcurl 测试
grpcurl -plaintext localhost:50051 Plugin/GetInfo
```

## 最佳实践

1. **性能优化**
   - 避免在 `GetData` 中执行耗时操作
   - 使用缓存减少重复计算
   - 合理设置更新间隔

2. **错误处理**
   - 捕获并记录所有异常
   - 返回有意义的错误信息
   - 实现优雅降级

3. **资源管理**
   - 及时释放资源
   - 避免内存泄漏
   - 合理使用协程/线程

4. **安全性**
   - 不要执行不受信任的代码
   - 验证输入数据
   - 限制资源使用

## 插件 API 版本

当前 API 版本：`v1`

API 版本通过 gRPC 元数据传递：

```go
md := metadata.New(map[string]string{"api-version": "v1"})
ctx := metadata.NewOutgoingContext(context.Background(), md)
```

## 常见问题

### Q: 插件无法启动？

检查：
1. 可执行文件是否有正确的权限
2. 端口是否被占用
3. 依赖是否正确安装

### Q: 数据不显示？

检查：
1. `GetData` 是否返回正确格式的数据
2. 插件是否已启用
3. 查看主程序日志

### Q: 如何支持多种语言？

WinStatGo 插件系统支持所有支持 gRPC 的语言，包括：
- Go
- Python
- C++
- Rust
- Node.js
- Java
- C#

## 更新日志

- **v1 (当前)** - 初始版本
  - 基本的插件接口
  - 数据采集
  - 配置管理

---

如有问题，请在 [GitHub Issues](https://github.com/Code-Bobbo/winstatgo/issues) 提交反馈。
