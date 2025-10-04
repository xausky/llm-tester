# LLM Tester

一个用于测试多个 LLM 模型性能的工具，支持命令行参数和交互式输入。

## 功能特性

- 支持多个 LLM 模型并发测试
- 实时显示测试结果和延迟
- 支持命令行参数和交互式输入
- 美观的终端界面

## 使用方法

### 命令行模式

```bash
# 基本用法
./llm-tester --url https://api.openai.com --key your-api-key

# 指定测试提示词和并发数
./llm-tester --url https://api.openai.com --key your-api-key --prompt "你好，请介绍一下自己" --concurrency 5

# 查看帮助
./llm-tester --help
```

### 交互式模式

```bash
# 交互式输入所有参数
./llm-tester --interactive

# 或者不提供必填参数，会自动进入交互式模式
./llm-tester
```

## 参数说明

- `--url`: API 基础 URL（必填）
- `--key`: API 密钥（必填）
- `--prompt`: 测试提示词（可选，默认为 "Hello, please provide a brief introduction of yourself."）
- `--concurrency`: 并发测试数量（可选，默认为 3）
- `--interactive`: 强制使用交互式模式

## 界面操作

- 使用 `↑/↓` 或 `j/k` 键滚动查看结果
- 按 `q` 或 `Ctrl+C` 退出程序

## 构建

```bash
go build -o llm-tester.exe
```
