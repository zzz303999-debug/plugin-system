# CLAUDE.md — Plugin-based Execution System

## Project Overview

一个 Go 1.20 实现的插件化执行系统。主程序通过动态加载 `.so` 插件完成数据处理，与具体业务逻辑彻底解耦。

## Constraints

- **语言**: Go 1.20
- **禁止**: HashiCorp Go Plugin 等现成插件框架
- **插件格式**: `.so`（Go 原生 `plugin` 包），同一 language 优先
- **外部依赖**: 最小化。如需第三方库，必须在 README 中说明理由

## Development Principles

1. **Incremental MVP first** — 先跑通核心链路（接口定义 → 加载 → 执行），再叠加进阶功能
2. **One commit per logical unit** — 每个 commit 对应一个可验证的功能单元
3. **Test before advance** — 每个功能单元必须可编译、可运行验证，再进入下一步
4. **模块边界清晰** — `pkg/pluginapi` 放公开接口，`internal/` 放实现细节，`plugins/` 放具体插件
5. **异常不传播** — 任何插件失败/panic 都不能导致主程序崩溃

## MVP Scope (Phase 1)

1. 统一插件接口 (`Name`, `Version`, `Run`)
2. 从目录加载 `.so` 插件
3. 顺序执行所有已启用插件
4. 汇总结果并输出

## Phase 2

5. 插件启用/禁用管理 + `plugins.json` 配置
6. 并发执行模式
7. 超时控制 + panic 恢复（异常隔离）

## Phase 3

8. 完善的 CLI（list/enable/disable/run）
9. 多个示例插件
10. README 文档

## Git Convention

- 分支: `main`
- Commit 格式: `<type>: <description>`（如 `feat: define plugin interface`, `feat: implement loader`, `docs: add README`）
- 每个 commit 后验证 `go build` / `make` 通过

## Key Technical Decisions

- **接口包放 `pkg/pluginapi`**（非 `internal`）——允许未来外部模块独立开发插件
- **Go 原生 `plugin` 包**——无第三方依赖，符合约束
- **`context.WithTimeout`** 实现超时控制
- **`recover()` + 独立 goroutine** 实现异常隔离
