# Rednote MCP 项目状态

## 目标与决定
- 2026-12-02 用户明确选择只接官方开放接口，浏览器自动化排除；“全部能力”限定于已开放且适用于本应用的接口，不能承诺未开放的笔记功能。
- 独立设计和实现 MCP，先提供本地内容整理工具。
- 手动登录后的网页浏览、上传、发布尚未实现；保留现有平台能力门槛。
- 若未来复用第三方代码或资产，先审查许可并保留必要归属。

## 最新进展
- 2026-12-03：用户明确回复“公开吧”，已将 Jorgut/rednote-mcp 改为 PUBLIC，并正式发布 v0.2.0（isDraft=false）。正式地址：https://github.com/Jorgut/rednote-mcp/releases/tag/v0.2.0 。保留原始已发布 ZIP 与校验清单；在当前 README/接入说明更正归档内历史 private 提示。SkillHub 尚未上传。
- 2026-12-03：GitHub v0.2.0 草稿版本已创建，附 MCP 源码 ZIP、Skill ZIP、manifest.json；远端附件 uploaded，SHA-256 与本地一致。标签对应 3cfa4f0。草稿地址：https://github.com/Jorgut/rednote-mcp/releases/tag/untagged-0f7f30dc5f56258b9510 。源码和下载说明已推送，仓库仍 private，未公开 Release、未上传 SkillHub。下一步请用户明确决定是否公开仓库及发布 Release；当前不能对外宣传匿名可下载。
- 2026-12-03：5 组更新已成功推送至 GitHub main（923ee57）。下载说明已含仓库地址和 v0.2.0 标签约定；继续生成与源码一致的交付 ZIP、SHA-256 清单及 GitHub 草稿版本。公开分享的剩余决定是仓库可见性；没有用户明确授权前保持 private。SkillHub 尚未上传。
- 2026-12-03：用户授权开始更新 GitHub 与准备 Skill 分享。GitHub Jorgut 登录及推送权限已核验，仓库 private，远端 main 为 692d376、无并发新增提交。补齐版本化下载说明与私有访问限制，发布前构建、race 测试、vet、Skill 校验通过；按 5 个逻辑提交整理并准备 GitHub 草稿版本。不改变仓库可见性，不进行 SkillHub 提交。
- 2026-12-02：0.2.0 构建、go vet、go test -race、Skill 校验通过；真实 stdio 握手发现 10 个工具，9 个工具本地调用通过，政策网络调用尚未实测。交付包采用文件白名单，见 docs/release-validation.md；账号真实联调等待获批应用凭证，未在客户端安装、未上传 GitHub/SkillHub。
- 2026-12-02：按官方 API 文档实现设备授权、受间隔约束的单次轮询、基础资料、令牌内存刷新和本地清除；固定域名、拒绝重定向、错误不回显凭证。新增按需政策来源检查与配套 Skill 0.2.0。需要运营者获批应用及接入场景；不复用小工具凭证，不持久化令牌。真实接口待配置联调。
- 2026-12-02：用户要求实现完整账号内容流程并准备 Skill 分享。已核查官方 scopes 仍仅开放 basic_info；完整浏览器路线已发起确认，未得到答复前保留原禁用状态。新增 skills/rednote 配套 Skill 与 docs/implementation-plan.md 验收计划。Skill 是 MCP 的使用流程，不替代服务；尚未上传。SkillHub 随包指引要求 Beta 与独立确认，不复用先前 Prod 小工具登录作为上传权限证据。
- 2026-12-02：继续以 MCP 服务交付。新增 rednote_save_draft，由 REDNOTE_DRAFT_DIR 配置保存目录，独立 JSON 文件避免覆盖。修复原有 jsonschema 标签导致启动 panic 的问题。真实 stdio 验证通过：握手、4 个工具发现与调用、保存内容及空标题拒绝。尚未在 Codex 客户端配置加载；小工具 CLI 授权与此服务独立。
- 2026-11-02：新增草稿整理工具，返回用户提供的正文与素材引用，不读取素材文件、不保存、不发布；补齐能力列表。规划工具已存在。

## 下一步
- GitHub 源码与草稿附件已就绪；等待用户确认公开仓库及发布 Release，再核查 SkillHub 外部 MCP 依赖规则和上传流程。
- 配置实际 MCP 客户端并验证使用体验，再评估账号连接方案。
- 当前没有自动政策监测任务。
