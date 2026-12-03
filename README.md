# Rednote MCP

Rednote 0.2.0 is a local stdio MCP server, accompanied by a shareable Agent Skill in `skills/rednote`. The Skill describes how to use the server; it does not install or replace it. This project is not a Xiaohongshu H5 mini-tool.

## Scope

Only official open interfaces are used. Local content preparation works without an account. Official device authorization and basic profile access are implemented but require the operator's approved application and appropriate platform approval for this integration scenario. Live account integration has not been verified.

Search, feed reading, note upload, publishing and scheduled publishing are not implemented: the checked public scopes documentation exposes only `basic_info`. Browser automation and private endpoints are excluded by the project owner's decision.

## Build and connect

Repository: [Jorgut/rednote-mcp](https://github.com/Jorgut/rednote-mcp). The repository is public. Version 0.2.0 uses tag `v0.2.0`; download the MCP source and companion Skill from the [release page](https://github.com/Jorgut/rednote-mcp/releases/tag/v0.2.0).

The 0.2.0 archives were prepared while the repository was private. Their historical access warning is superseded by publication on 2026-12-03; they are now publicly downloadable. See the current [setup guide](skills/rednote/references/setup.md).

```sh
git clone --branch v0.2.0 https://github.com/Jorgut/rednote-mcp.git
cd rednote-mcp
```

Requires Go 1.24 or newer:

```sh
go build -o ./bin/rednote ./cmd/rednote
```

Configure a local stdio MCP client to run the absolute binary path. The client starts the service; it is not a web server. Clients that accept only remote MCP connections cannot directly run this binary. See [Skill connection instructions](skills/rednote/references/setup.md) for an example.

| Environment variable | Purpose |
|---|---|
| `REDNOTE_DRAFT_DIR` | User-chosen local output directory; saving is disabled if absent |
| `REDNOTE_APP_ID` | Operator's approved Open Platform application ID |
| `REDNOTE_APP_SECRET` | Application secret injected into the server environment; never distribute or send in chat |
| `REDNOTE_ACCOUNT_ENV` | `prod` (default) or `beta`; uses fixed official endpoints |

Account credentials are held only in process memory. Restarting requires authorization again. The server does not reuse SkillHub or mini-tool CLI credentials. Platform authorization is not revoked by clearing the local session.

## Tools

| Tool | Behavior |
|---|---|
| `rednote_capabilities` | Implementation states, configuration requirements and dated policy gates |
| `rednote_plan_note` | Outline from a topic and caller-provided key points |
| `rednote_prepare_draft` | Package supplied title, body and material references |
| `rednote_save_draft` | Create a unique local JSON file; never overwrite existing drafts |
| `rednote_check_policy_sources` | On-demand timestamp, HTTP status and hashes for two fixed official pages |
| `rednote_account_status` | Local session/configuration status without tokens |
| `rednote_login_begin` | Official device verification link and user code |
| `rednote_login_poll` | Check pending authorization once; enforce interval and slow-down responses |
| `rednote_get_basic_profile` | Read authorized basic profile; refresh expired access tokens when possible |
| `rednote_clear_local_session` | Discard local session and pending authorization from memory |

Example draft arguments:

```json
{"title":"小空间采光记录","body":"这里放入你准备好的正文。","materials":["living-room.jpg"]}
```

Material references are not opened, copied or uploaded. Draft tools do not verify facts, rights or platform compliance. Policy hashes do not interpret rules or configure recurring monitoring.

## Validation and sharing

```sh
go test -race ./...
go vet ./...
python3 /path/to/skill-creator/scripts/quick_validate.py skills/rednote
```

Account tests use simulated official responses; they do not establish platform approval or real interface permissions. Skill validation requires the separate Codex skill-creator validator.

Share the Skill with accurate dependency instructions and the separately provided MCP source package. Neither package should contain credentials, personal drafts, browser sessions or machine-specific configuration. SkillHub publication requires its own current platform validation and submission confirmation; nothing has been uploaded.

## Official reference snapshot

Checked 2026-12-02: [scopes](https://openaccount.xiaohongshu.com/docs/scope), [device authorization](https://openaccount.xiaohongshu.com/docs/device-flow), [API reference](https://openaccount.xiaohongshu.com/docs/api-reference). Only `basic_info` is publicly open in the checked scopes page. Device authorization requires an approved application; CLI and other integration scenarios need platform evaluation.

See [implementation plan](docs/implementation-plan.md) and [policy baseline](docs/policy-and-risk.md). Older policy notes retain their original dates.
