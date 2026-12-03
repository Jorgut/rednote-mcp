---
name: rednote
description: 使用 Rednote MCP 整理小红书选题、用户提供的事实和素材说明，准备文案草稿并保存到本地。用于内容准备及 Rednote MCP 接入排查。
metadata:
  version: "0.2.0"
---

# Rednote

Rednote 是配合 MCP 服务使用的内容助手。本 Skill 提供操作流程，MCP 执行工具调用。安装 Skill 不会自动安装、启动或授权 MCP。

## 连接与能力确认

先检查客户端是否能发现 `rednote_capabilities`。不能发现时，读取 [接入说明](references/setup.md)，协助用户配置本地服务。无法配置 MCP 的客户端应明确报告限制。

每次开始先调用 `rednote_capabilities`，以实际返回状态为准。权限快照有日期，不能当作实时政策结论。平台账号能力与小工具 CLI、SkillHub 登录相互独立。

## 内容流程

1. 从对话中取得主题、目标读者、目标和已有事实，调用 `rednote_plan_note`。只有影响结果的信息缺失时再问用户。
2. 按提纲协助写正文。MCP 只整理输入，不生成研究证据；缺少来源的事实标记为待核实，素材引用不代表已读取或取得授权。
3. 将标题、正文和素材引用传给 `rednote_prepare_draft`，检查返回的内容。
4. 用户要求保存时，调用 `rednote_save_draft`，交付其真实返回路径。未配置目录时按接入说明配置，不把“准备完成”说成“已经保存”。

## 当前边界

此版本仅接官方开放接口。账号授权操作先读取 [接入说明](references/setup.md)：检查 `rednote_account_status`，配置好已审核应用后调用 `rednote_login_begin`，向用户展示真实返回的授权链接及验证码，等待用户操作。按返回的 `poll_after_seconds` 调用 `rednote_login_poll`；不反复启动授权，不加快轮询。成功后可用 `rednote_get_basic_profile` 读取基础资料。`rednote_clear_local_session` 仅清除本地内存，不撤销平台授权。

用户要求检查政策时可调用 `rednote_check_policy_sources`。哈希不同不代表权限开放，哈希相同也不证明完整政策未变化。只检查固定页面，不是持续监控。

此版本没有笔记浏览、搜索、上传、预览、定时发布或发布工具。遇到这些请求时明确报告缺失能力，不借用其他服务的凭证，不虚构成功回执。可以交付现有草稿供用户手动操作。

本 Skill 不包含账号凭证、Cookie、用户草稿或本机浏览器配置。分享和打包时同样保留此边界。
