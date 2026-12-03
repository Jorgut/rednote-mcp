# 接入本地 Rednote MCP

需要能运行本地 stdio MCP 的客户端，以及 Go 1.24 或更高版本。远程连接型客户端不能直接运行本地二进制。

## 下载服务源码

项目仓库：[Jorgut/rednote-mcp](https://github.com/Jorgut/rednote-mcp)。本版本使用 `v0.2.0` 标签，与 Skill 的 0.2.0 版本对应。

```sh
git clone --branch v0.2.0 https://github.com/Jorgut/rednote-mcp.git
cd rednote-mcp
```

仓库及 [v0.2.0 下载附件](https://github.com/Jorgut/rednote-mcp/releases/tag/v0.2.0) 已于 2026-12-03 公开。附件内旧版文档提及私有仓库，属于打包时的历史状态，不再适用。下载遇到 404 时先核对链接与网络，不绕过访问限制。

从项目源码根目录构建：

```sh
go build -o ./bin/rednote ./cmd/rednote
```

在客户端 MCP 配置中设置服务名称 `rednote`，命令指向构建结果的绝对路径。需要保存时，把 `REDNOTE_DRAFT_DIR` 设置为用户选择的本地目录。使用客户端实际支持的配置格式，不直接覆盖已有配置。

支持 mcpServers 格式的客户端示例（替换两处绝对路径）：

```json
{
  "mcpServers": {
    "rednote": {
      "command": "/absolute/path/to/rednote",
      "env": {"REDNOTE_DRAFT_DIR": "/absolute/path/to/drafts"}
    }
  }
}
```

刷新客户端的 MCP 连接后应发现十个工具。先调用 `rednote_capabilities`，再用示例测试整理：

```json
{"title":"采光观察记录","body":"这里放用户确认的正文。","materials":["客厅照片.jpg"]}
```

以上参数用于 `rednote_prepare_draft` 或 `rednote_save_draft`。后者会实际写入新 JSON 文件；前者只返回结果。保存工具不打开素材引用文件，也不会把素材复制进草稿。

若缺少服务源码或已验证的二进制，不声称仅靠此 Skill 已能调用 MCP。本版本提供源码构建方式，没有自动安装程序或预编译二进制。构建时需要联网下载 go.mod 指定的依赖。

## 官方账号接入

需要运营者在小红书开放平台申请并获批适用于此接入场景的应用。把 `REDNOTE_APP_ID` 和 `REDNOTE_APP_SECRET` 配置到服务进程环境，密钥通过本机安全的凭证管理方式注入，不发送到聊天、不写入 Skill、不放进分发包。可选 `REDNOTE_ACCOUNT_ENV=prod|beta`，默认 prod。禁止借用小工具 CLI、SkillHub 或其他应用的凭证。

官方设备授权文档面向 Web/车机服务端；命令行及其他接入形态需向平台评估确认。本地 MCP 服务只是实现此协议，不能代替平台对应用和场景的审批。分享时不分发运营者的 app_secret；使用者需配置自己的已获批应用，或采用另行审批和实现的托管服务。

账号工具只申请 `basic_info`，凭证仅存进程内存，重启丢失；当前不提供磁盘持久化。授权链接由官方接口返回，用户在手机完成授权，MCP 不收集密码。调用 poll 得到 authorized 才算授权成功。

基础资料接口会在访问令牌过期时尝试刷新。读取失败应报告真实错误码，不能说已取得资料。真实接口联调尚未完成。

官方依据：
- https://openaccount.xiaohongshu.com/docs/device-flow
- https://openaccount.xiaohongshu.com/docs/api-reference
- https://openaccount.xiaohongshu.com/docs/scope
