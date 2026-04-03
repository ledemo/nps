# NPS — 内网穿透服务端

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)

NPS 是一个轻量级的内网穿透**服务端**，部署在公网服务器上，负责接收 NPC 客户端的连接并将公网端口的流量转发到内网目标地址。

> 配套客户端：[github.com/ledemo/npc](https://github.com/ledemo/npc)

---

## 功能特性

- TCP 端口转发，支持任意内网地址和端口
- Web 管理界面，可视化管理端口映射规则
- 手机验证码登录（需配置短信 API）
- 实时显示 NPC 客户端在线状态
- 每条映射规则独立显示运行状态（正常 / 客户端离线 / 未监听）
- 规则持久化存储，重启自动恢复
- 单文件无依赖，跨平台静态编译

---

## 架构

```
公网用户
   │
   ▼
NPS 服务端（公网服务器）
   │  控制端口 :8024   ← NPC 注册 & 心跳
   │  隧道端口 :8025   ← NPC 数据隧道
   │  Web 端口 :8080   ← 管理界面
   │  业务端口 :xxxx   ← 公网访问入口
   │
   ▼
NPC 客户端（内网机器）
   │
   ▼
内网目标服务
```

---

## 快速开始

### 1. 下载或编译

```bash
git clone https://github.com/ledemo/nps.git
cd nps

# 编译（当前平台）
go build -o nps .

# 交叉编译 Linux amd64
GOOS=linux GOARCH=amd64 go build -o nps .
```

### 2. 启动服务端

```bash
# 使用启动脚本（推荐）
bash start.sh start

# 或直接运行
./nps \
  -control :8024 \
  -tunnel  :8025 \
  -web     :8080 \
  -rules   rules.json \
  -sms-url   "https://your-sms-api.com/send" \
  -sms-token "your-token"
```

### 3. 访问管理界面

打开浏览器访问 `http://your-server-ip:8080`，使用手机验证码登录。

### 4. 启动 NPC 客户端

在内网机器上安装并运行 [NPC](https://github.com/ledemo/npc)，连接到本服务端。

### 5. 添加端口映射规则

在管理界面添加规则：

| 字段 | 示例 | 说明 |
|------|------|------|
| 客户端 ID | `my-client` | NPC 启动时指定的 `-id` |
| 内网目标地址 | `127.0.0.1:3000` | NPC 所在机器可访问的地址 |
| 公网监听端口 | `8088` | 公网暴露的端口 |
| 备注 | `开发服务` | 可选描述 |

---

## 启动参数

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `-control` | `:8024` | NPC 控制连接端口 |
| `-tunnel` | `:8025` | NPC 数据隧道端口 |
| `-web` | `:8080` | Web 管理界面端口 |
| `-rules` | `rules.json` | 规则持久化文件路径 |
| `-sms-url` | — | 短信 API 地址 |
| `-sms-token` | — | 短信 API Token |
| `-log` | — | 日志文件路径（不填则只输出到终端） |

---

## 服务端防火墙配置

需要开放以下端口的入方向访问：

| 端口 | 用途 |
|------|------|
| `8024` | NPC 控制连接 |
| `8025` | NPC 数据隧道 |
| `8080` | Web 管理界面 |
| 各业务端口 | 端口映射规则中配置的公网端口 |

---

## 文档 & 教程

完整部署教程请参考：[https://doc.54beniao.com/kms/3258/3744](https://doc.54beniao.com/kms/3258/3744)

---

## 相关项目

| 项目 | 地址 | 说明 |
|------|------|------|
| NPC 客户端 | [github.com/ledemo/npc](https://github.com/ledemo/npc) | 运行在内网机器上的客户端 |

---

## License

MIT
