---
slug: add-game-native-parity
status: approved
intent: clear
review_required: true
plan_path: .omo/plans/add-game-native-parity.md
plan_sha256: a1a6fb721deb23aabe85d062b121facc34ed0ee02889a81cfd9267d4c6465f35
review_round_id: 4
review_round_limit: 5
pending-action: plan approved; implementation requires separate instruction
review:
  plan_reviewer:
    status: approved
    workspace_root: null
    runtime_home: null
    target: .omo/plans/add-game-native-parity.md
    round_id: 4
    plan_sha256: a1a6fb721deb23aabe85d062b121facc34ed0ee02889a81cfd9267d4c6465f35
    launch_id: st_01a21e4c
    session: null
    result: "OKAY — IS-1 through IS-6 have executable acceptance criteria. No blocking findings. The reviewed plan is identified by the SHA-256 above; no implementation acceptance occurred."
approach: Preserve the reviewed prototype's interaction contracts; implement durable import, validation and source resolution in shared core first, then wire native routes and verify on actual desktops.
---

# Draft: add-game-native-parity

## Affected user and ideal state
<!-- Who this output touches (a customer, another programmer, a program or agent consuming it - often more than one) and how each uses it today and will use it after. -->
<!-- IS-n | property of the ideal state: nothing snags, feels odd, regresses, or degrades for them | reason -->
<!-- GAP-n | difference between IS-n and today | reason | closed by todo(s) -->

## Components (topology ledger)
<!-- Lock the SHAPE before depth. One row per top-level component that can succeed or fail independently. -->
<!-- id | outcome (one line) | status: active|deferred | evidence path -->

## Open assumptions (announced defaults)
<!-- Record any default you adopt instead of asking, so the user can veto it at the gate. -->
<!-- assumption | adopted default | rationale | reversible? -->

## Findings (cited - path:lines)

## Decisions (with rationale)

## Scope IN

## Scope OUT (Must NOT have)

## Open questions

## Approval gate
status: approved-for-plan-and-review
User selected 编写并送审. R1 rejected; R2 independently reviews the revised digest above. This does not authorize implementation, remote push, or distribution.
<!-- When exploration is exhausted and unknowns are answered, set status: awaiting-approval. -->
<!-- That durable record is the loop guard: on a later turn read it and resume at the gate instead of re-running exploration. -->

### 2026-11-27 — exploration checkpoint (not implementation approval)
基线 main 31ec17b；已有 8 个 tracked 修改及未跟踪 HTML/工具目录，不得混入提交。原型 SHA-256 0aaa919d8b246dc600eb3fd90bd3ba87fb625a4b9ea930089a3d2e2af7b8929d。
使用者：初装、回访玩家、持有已有存档/多版本备份的人；平台账号和凭据所有者。目标是路径一致、选择可撤销、明确失败原因、源数据不变；维护者只维护一套共享核心。
C1 首次/日常共用添加游戏、快速抽屉、关闭/返回/退出与焦点；C2 新建、草稿/隔离、版本/加载器真实目录、OptiFine；C3 导入信息/普通游戏引用注册/继承链重验/单批；C4 ZIP/mrpack/Prism/Plain、本地路径拖放、多版本目标/数据归属/恢复；C5 社区精确匹配、可验证下载、署名/官方页；C6 核心离线契约、i18n、三平台分层及原生取证。
真实响应（非发布承诺）见 add-game-native-api-evidence.json。Mojang latest.release=26.3；Forge 1.21.1 latest 52.1.21 vs recommended 52.1.20；Quilt 列表首项带 beta 且没有 stable，不能拿第一条推断稳定。Modrinth /members 的 maintainer 与原型静态团队名不同，不可假充作者。CF 精确 542763/3567550 项目与文件均 200，有大小、两种哈希；未下载文件、未实测拒绝与 Modrinth 等价授权。
UI/库：game_wizard.rs 的 WizardPage + setup/first_run.rs、navigation/{actions,navigation,shell}.rs 和 drawer.rs 拥有导航及实际动作，禁止从 HTML 模拟器移植持久化规则。GPUI Kit =0.10.0，gpui-pre =0.3.12，组件直接用锁定 registry；ActionRow 修改前已有本地改动。
核心：game_import/discovery.rs:176 及 metadata.rs 已有完整性门槛；catalog/registration.rs:13-117 注册时只复核叶/父 ID，catalog/fingerprint.rs 的整链验证可复用；Plain ZIP 多个目标目前落入 NeedsSelection，并非多实例批处理。library.rs + modpack/initialize.rs 负责 Managed staging / recovery，Registered 只能引用；不允许把共享存档任意复制到每个游戏或把含凭据内容解压。
平台：遵循 AGENTS.md、justfile、docs/test-platforms.md。未来实现至少 Linux ARM64/Windows AMD64 真实 360×720 正常动效交互；macOS just check，其他平台按契约和推送策略复核。没有运行 native/游戏测试，无交付完成声明。GitHub 公开 issue/PR REST 200 均为空，gh TLS 失败未降级证书。
待用户：发行版 CF credential 供应方式；多版本归档与公共存档/数据的处理；生产快速版本固定/更新边界及最近使用持久化（区分原型）；TDD 策略。需要审批简报后才生成计划。
已确认 D1：多版本 ZIP 的共享内容为每个应使用它的选中目标复制独立副本；预检膨胀、容量，目标部分成功独立可恢复。本机 Registered 数据绝不复制。
已确认 D2（修订）：不部署代理服务，不加 Key 设置页。`CURSEFORGE_API_KEY` 除运行时配置外，允许从 GitHub Actions Secret 或本地开发环境在构建时注入并内嵌；不把值写入源码、日志、fixture 或提交。凭据只发给官方 API，不传给下载 CDN 或 Modrinth；未配置时不阻断本地识别。
D2a 已确认：用户选择「也用于公开安装包」，希望开箱可用。GitHub Actions Secret 或本地环境作为构建输入，二进制内嵌的值应视为接收者可提取。公开分发含 Key 的产物前，由发布负责人确认该应用获得的 CurseForge 授权覆盖此分发方式；一次 API 200 不能证明分发许可。未确认时不发布含 Key 的产物，仍可发布不含 Key 的构建并支持运行时环境变量。不新设代理，不把真实 Key 写入仓库、fixture、日志、构建缓存附件或计划；测试使用无效哨兵值。此次规划未构建、上传或发布任何产品。
D3 / D4 / D5：快速配置随 Block 发版固定（当前候选 26.3，离线不查 latest）；最近使用跨重启持久化，只在成功创建后更新、去重最近 3 个；核心 TDD，UI 随步骤回归并做 Linux ARM64 和 Windows AMD64 原生交互验收。
Prism 对照（2026-11-27 读取官方 11.1.1，annotated tag 402156a → commit 7d2d3c1ec6fcf8255ebacd02d9f792688575dfb4）：buildconfig/BuildConfig.cpp.in:114 编译时默认值；launcher/Application.cpp:885–887,1877–1882 运行时覆盖优先、默认允许 MR 回退。公开 workflow 不证明具体发布件使用了哪份 CI Secret。Prism README 要求衍生产品换自己的 Key。
FileResolvingTask.cpp:132–186 对无有效 URL 且有 SHA-1 的项查 MR /version_files；FlameInstanceCreationTask.cpp:548–587 使用精确 CF file 下载页处理手动项。Block 不采用凭名字判断验证或单选 MR primary 文件：按精确哈希在 files[] 选择正确条目，验证大小与已知摘要；没有发布来源证据时走手动 Pending。
修正早期 D2 的笼统 CDN 禁止：CurseForge 2026-06-10 公告指名 edge.forgecdn.net 支持/要求 x-api-key，Prism 11.0.3 #5671 对 API 与指定下载 host 分别鉴权。只允许向精确 HTTPS API origin 及确需的官方 CDN origin 发送；不要跨域透传、不要通配 CDN、不要 URL query 带 Key。401 是凭据问题，不等于作者拒绝。未认证实测 CDN，未读取 Prism Key、检查二进制或访问其私有 CI。

## Current prototype reconciliation — planning only, awaiting owner decisions
Baseline: current HTML SHA-256 `67f24b6f3dc2f7b56551a951201daed7b685c918c56aea6af0c50b91e8744c5e`; old formal plan still awaits independent approval. Preserve previous decisions. Reuse `DrawerPages` for quick list/details/reason/preflight; JavaRow tag only describes Java. Represent a persistent import operation after automatic downloads, not an inline per-file picker in review: stable instance/operation, one multi-file domain intake, authoritative digest and size, idempotent Store binding, restart, task list progress, no second instance or premature success. Keep missing identity distinct from missing local bytes. Native launcher already has Mojang catalogue and Azul fallback; never fabricate Mojang Linux ARM64 or equate an announcement cutoff with a working native launch. Pending interview: composite import severity, macOS optional AMD64 route for a native-capable game, and any additional owner-level fork surviving core analysis. Formal plan not rewritten or approved.
Owner reply: 按照这个方向整理。 Approval is for the revised plan and review only. Resolve actual launch blockers by ability to launch, not earliest warning. Initiating independent review on the revised content; old receipts are historical.
