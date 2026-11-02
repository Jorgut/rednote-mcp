# Rednote policy and risk baseline

**Checked:** 2026-10-30 (Asia/Almaty)

## Official capability snapshot

- Open Platform: OAuth 2.0 account authorization and `basic_info` are documented as available.
- `read_notes`, `write_notes`, `user_profile`, and `read_followers` are listed as planned. Sensitive scopes require additional review.
- Share Open Platform supports app-mediated sharing in principle; its homepage currently reports that intake is paused.
- No official public API was verified for note search, feed reading, comments, likes, favorites, or follow actions.

## Rednote feature gates

| Feature | Initial state | Gate to change state |
|---|---|---|
| Official OAuth and basic profile | planned | Register an app, receive approval and credentials, implement consent and token lifecycle, review data handling |
| Read notes and search | planned | Official scope/API documented and approved for our app |
| Publish notes | planned | Official publishing capability and explicit platform approval; human confirmation for each publication |
| Comments, likes, favorites, follows | planned | Official capability and policy review; require explicit user intent per action |
| Browser automation/private endpoints | disabled | Keep disabled unless written authorization and a documented policy basis are established |
| Policy monitoring | planned | Implement scheduled checks with source snapshots, change diffs, and human review |

Unknown or changed policy should keep a capability gated. Do not use policy checks to evade platform controls or automate high-volume activity.

## Sources to monitor

1. [Open Platform home](https://openaccount.xiaohongshu.com/)
2. [API reference](https://openaccount.xiaohongshu.com/docs/api-reference)
3. [Authorization scopes](https://openaccount.xiaohongshu.com/docs/scope)
4. [Open Platform FAQ](https://openaccount.xiaohongshu.com/docs/faq)
5. [Share Open Platform](https://agora.xiaohongshu.com/)
6. Official community governance announcements, including the platform's verified governance account and official policy/help-center pages.

## Monitoring procedure to implement

A scheduled job should fetch only the official sources above, retain the check time and content hash, and produce a human-readable diff when a page changes. A change should create a review item; it must not automatically enable a tool. If a source is unavailable, stale, or ambiguous, affected capabilities remain in their previous gated state. Do not collect account cookies or user content as part of policy monitoring.
