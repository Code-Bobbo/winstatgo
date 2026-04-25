# WinStatGo

[![Go Build](https://github.com/code-bobbo/winstatgo/actions/workflows/build.yml/badge.svg)](https://github.com/code-bobbo/winstatgo/actions/workflows/build.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/code-bobbo/winstatgo)](https://goreportcard.com/report/github.com/code-bobbo/winstatgo)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

一款使用 Go 语言编写的轻量级 Windows 系统监控工具，可在悬浮窗口或任务栏中实时显示网速、CPU/内存占用和硬件温度。

![WinStatGo 截图](docs/screenshot.png)

## ✨ 功能特性

- **网络监控** - 实时上传/下载速度显示，自动换算单位 (B/KB/MB/GB)
- **系统资源** - CPU 占用率、内存占用率监控
- **硬件温度** - CPU、GPU、硬盘温度监控
- **多种显示模式**
  - 悬浮窗口（可拖拽、始终置顶、透明背景）
  - 任务栏嵌入显示
  - 系统托盘图标
- **自定义皮肤** - 支持自定义背景图片和颜色
- **插件系统** - 基于 gRPC 的插件扩展机制（开发中）
- **多语言支持** - 支持中文、英文等

## 📦 安装

### 下载预编译版本

从 [Releases](https://github.com/code-bobbo/winstatgo/releases) 页面下载最新版本。

### 从源码编译

```bash
# 克隆仓库
git clone https://github.com/code-bobbo/winstatgo.git
cd winstatgo

# 编译
go build -o winstatgo.exe ./cmd/winstatgo

# 运行
./winstatgo.exe
```

### 系统要求

- Windows 10/11 (64位)
- 硬件温度监控可能需要管理员权限

## 🚀 快速开始

1. 运行 `winstatgo.exe`
2. 任务栏左侧会出现一个悬浮窗口，显示网速和系统资源占用
3. 右键点击窗口或系统托盘图标可访问设置
4. 在设置对话框中自定义显示项目、外观和行为

## ⚙️ 配置

配置保存在 `config.ini` 文件中（位于程序目录或 `%AppData%\WinStatGo`）：

```ini
[General]
Language=zh_CN
AutoStart=true
CheckUpdate=true

[Display]
ShowCPU=true
ShowMemory=true
ShowNetwork=true
ShowTemperature=false

[Network]
Adapter=auto
UpdateInterval=1000

[Appearance]
Skin=default
Opacity=255
AlwaysOnTop=true
MousePenetrate=false
```

## 🔌 插件开发

WinStatGo 支持基于 gRPC 的插件扩展。详见 [插件开发指南](docs/PLUGIN_DEVELOPMENT.md)。

> **注意**：插件系统目前处于开发中，API 可能会有变化。

### 插件示例

```go
// 实现 Plugin 服务
func (p *MyPlugin) GetData(ctx context.Context, req *api.DataRequest) (*api.DataResponse, error) {
    return &api.DataResponse{
        Items: []*api.DataItem{
            {Name: "MyMetric", Value: "42", Unit: "units"},
        },
    }, nil
}
```

## 🛠️ 开发

### 项目结构

```
winstatgo/
├── cmd/winstatgo/        # 程序入口
├── internal/
│   ├── collector/        # 数据采集（网络、CPU、内存、温度）
│   ├── ui/               # UI 组件（悬浮窗口、任务栏、托盘）
│   ├── config/           # 配置管理
│   ├── plugin/           # 插件系统
│   └── i18n/             # 国际化
├── pkg/api/              # 插件公共 API
├── assets/               # 图标、皮肤、语言文件
└── docs/                 # 文档
```

### 运行测试

```bash
go test ./...
```

### 构建发布版本

```bash
# Windows
go build -ldflags="-H windowsgui" -o winstatgo.exe ./cmd/winstatgo
```

## 🤝 参与贡献

欢迎参与贡献！请随时提交 Pull Request。

1. Fork 本仓库
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 提交 Pull Request

## 📝 许可证

本项目采用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件。


## 📧 联系方式

如有问题或建议，请提交 [Issue](https://github.com/code-bobbo/winstatgo/issues)。

---

**[⬆ 返回顶部](#winstatgo)**
