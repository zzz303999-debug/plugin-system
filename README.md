# Plugin-based Execution System (插件化执行系统)

本项目实现了一个基于 Go 原生 `plugin` 机制的插件化架构系统。主程序与业务逻辑完全解耦，支持动态加载、并发执行、异常隔离和超时控制。

## 1. 整体架构设计

系统由以下核心模块组成：

- **Plugin API (`pkg/pluginapi`)**: 定义了统一的插件接口 `Plugin`。所有插件必须实现此接口。
- **Plugin Manager (`internal/plugin`)**: 负责插件的发现、加载、状态管理（启用/禁用）以及并发执行逻辑。
- **Configuration (`config/plugins.json`)**: 持久化存储插件的启用状态。
- **Main Program (`cmd/main`)**: 系统入口，负责初始化管理器、处理 CLI 命令并分发数据。

### 架构图 (逻辑流)
```text
[ 输入数据 ] 
     |
     v
[ Main Program ] <--> [ Configuration (plugins.json) ]
     |
     v
[ Plugin Manager ] 
     |
     +--- 加载 --- [ build/*.so ]
     |
     +--- 分发 (并发 + 超时控制 + Panic 恢复)
     |     |
     |     +--> [ Plugin A (Run) ]
     |     +--> [ Plugin B (Run) ]
     |     +--> [ Plugin C (Panic!) ] --> 隔离并记录错误
     |
     v
[ 结果汇总 (Aggregation) ]
```

## 2. 核心设计思路

### 2.1 解耦机制
主程序通过 `pkg/pluginapi` 中定义的接口与插件交互。在编译时，主程序完全不引用任何具体插件的代码。插件被编译为独立的 `.so` 文件，在运行时通过 `plugin.Open` 动态加载。

### 2.2 异常隔离
由于 Go 的原生插件与主程序运行在同一个进程空间，插件中的 `panic` 会导致整个进程崩溃。为了实现隔离，管理器在调用插件的 `Run` 方法时使用了 `defer recover()`。
```go
go func() {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("panic: %v", r)
        }
        close(done)
    }()
    output, err = lp.Plugin.Run(data)
}()
```

### 2.3 并发与超时控制
管理器使用 `sync.WaitGroup` 并发执行所有已启用的插件，并通过 `context.WithTimeout` 实现对每个插件执行时间的控制（默认为 5 秒）。如果插件执行超时，管理器会记录超时错误并继续汇总其他结果。

## 3. 技术选择与取舍

- **Go Plugin (`.so`)**: 选择了 Go 原生插件机制，因为它性能高、开发门槛低。虽然它有“无法卸载”和“编译环境必须一致”的限制，但对于同语言扩展场景是最直接的方案。
- **JSON 配置**: 使用简单的 JSON 文件管理插件状态，易于阅读和手动修改。
- **Map-based Data Flow**: 输入输出均使用 `map[string]interface{}`，提供了最大的灵活性，能够适配不同业务插件的需求。

## 4. 如何开发和添加一个新插件

1.  **实现接口**: 创建一个新的目录（如 `plugins/myplugin/`），编写 Go 代码并实现 `pluginapi.Plugin` 接口。
2.  **导出符号**: 在 `main` 包中定义一个名为 `Plugin` 的变量：
    ```go
    var Plugin pluginapi.Plugin = &MyPlugin{}
    ```
3.  **编译插件**:
    ```bash
    go build -buildmode=plugin -o build/myplugin.so ./plugins/myplugin/main.go
    ```
4.  **运行**: 将 `.so` 文件放入 `build/` 目录，启动主程序即可自动识别。

## 5. 项目运行说明

### 环境要求
- Go 1.20+
- macOS/Linux (Go plugin 不支持 Windows)

### 快速启动
```bash
# 编译主程序和所有示例插件
make all

# 运行（执行所有插件）
make run
```

### CLI 命令
```bash
# 查看所有已加载插件及其状态
./plugin-system -dir build -list

# 启用/禁用插件
./plugin-system -dir build -enable logger
./plugin-system -dir build -disable faulty

# 开启热加载模式（持续监控目录并执行）
./plugin-system -dir build -watch
```

## 6. 进阶特性实现说明
- **并发执行**: 所有插件在独立的 Goroutine 中运行。
- **异常隔离**: 捕获 Panic 并返回堆栈信息，确保主程序稳定。
- **超时控制**: 插件执行超过 5s 会被强制标记为超时失败。
- **热加载**: 通过 `-watch` 模式，系统会定期重新扫描 `build/` 目录，加载新出现的插件。
