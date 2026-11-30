# add-game-native-parity - Work Plan

## TL;DR (For humans)
<!-- Fill this LAST, after the detailed plan below is written, so it summarizes the REAL plan. -->
<!-- Plain English for a non-engineer: NO file paths, NO todo numbers, NO wave/agent/tool names. -->

**Who this is for and what changes for them:** 首次与日常玩家从同一入口添加游戏；玩家知道导入的是哪个游戏、哪些文件能验证，以及存档放在哪里。

**核心路径：** 自动选 Java 时先复用；发现列表、详情和风险说明在同一 Drawer 内进退；自动下载结束后缺件从原任务继续。

**What you’ll get:** 原生创建与导入、版本选择、受限依赖处理、可恢复的多游戏导入，以及逐项可重现的验证方法。

**Why this approach:** 原型决定交互，不决定文件信任或安装成功；这些规则由共享核心统一处理。

**What it will NOT do:** 不替换原生技术栈，不改写来源游戏，不用不可靠的同名文件替代依赖。

**Effort:** XL
<!-- Effort is exactly ONE band, never hours/days. Quick = single edit, minutes of agent work; Short = one focused change, a few files; Medium = multi-file feature in one session; Large = several waves, one long session; XL = multi-session or architectural work. A written duration is rewritten to a band. -->
**Risk:** High — 玩家存档、部分成功恢复和应用凭据分发。
**Decisions to sanity-check:** 公共数据按所选版本复制；固定快速预设；跨重启最近记录；公开含 Key 产物需匹配发行授权。

本轮只交付计划；评审通过并另行启动执行后才修改原生代码。

---

> TL;DR (machine): XL · high risk · six outcome groups, twelve implementation increments, four final verification lanes.

## Scope
### Affected user and ideal state
<!-- From the draft ledger: who this touches and how they use the result, then one IS row per property with its reason, then one GAP row per difference with its reason. Every todo below closes a GAP row; ## Success criteria proves every IS row. -->
**Affected user:** 首次玩家、回访玩家、已有安装/多版本备份持有者及发布维护者。今天需跨不同入口并手动判断身份，完成后只在一套原生流程处理。

| Row | Statement | Reason |
| --- | --- | --- |
| IS-1 | 引用和导航分开，首次与日常无重复向导 | 不重复确认 |
| GAP-1 | GameChoice 与 GetStarted 分叉、页脚和标题栏不统一 | 见下列任务与源码 |
| IS-2 | 只读来源事实与实例配置分离 | 避免把来源数据当可写值 |
| GAP-2 | 现存单包检查与目录来源界面没有共享详情契约 | 见下列任务与源码 |
| IS-3 | 归档多版本独立数据并可重试，不改玩家源文件 | 保存世界与明确结果 |
| GAP-3 | Plain 单个 target，注册未在落盘前重走父链 | 见下列任务与源码 |
| IS-4 | 只安装身份和完整性均可证明的文件，不泄漏应用凭据 | 保护用户和平台授权 |
| GAP-4 | CF ID-only 阻塞且发布身份缺失 | 见下列任务与源码 |
| IS-5 | 真实目录的选择、草稿、缓存与提交行为一致 | 减少误选和错配 |
| GAP-5 | 版本/Loader 的过滤与标签、近用状态不完整 | 见下列任务与源码 |
| IS-6 | 跨平台原生交互、可访问性与语言均有可追溯证据 | 不把界面模拟误作产品支持 |
| GAP-6 | 场景依赖模拟数据，不能证明实际文件导入或 OS 交互 | 见下列任务与源码 |

### Must have
Authoritative decisions: 2026-11-27 owner approved writing and independent review only. Planning evidence: `.omo/drafts/add-game-native-api-evidence.json`; local native baseline `31ec17b`; visual reference `add-game-prototype.html` SHA-256 `67f24b6f3dc2f7b56551a951201daed7b685c918c56aea6af0c50b91e8744c5e`. The prototype is untracked: preserve it in the existing checkout; the contracts below, not placeholder fixture data, govern execution.
原型决定交互，不是平台支持证明。可复查来源：Mojang [版本索引](https://piston-meta.mojang.com/mc/game/version_manifest_v2.json) 的 releaseTime、每版有摘要的详细清单 javaVersion/库规则，以及 [运行时目录](https://piston-meta.mojang.com/v1/products/java-runtime/2ec0cc96c44e5a76b9c8b7c39df7210883d12871/all.json) 的平台键→组件→manifest；不能用渠道存在或发布日期代替实际可启动性。Modrinth [mrpack 规范](https://support.modrinth.com/en/articles/8802351-modrinth-modpack-format-mrpack) 与 [CurseForge File / FileHash](https://docs.curseforge.com/rest-api/) 分别决定文件身份；摘要算法取可信元数据，而非照抄 HTML 示例的 SHA-256。GPUI 外部路径和选择器以 Cargo.lock 对应 gpui-pre 0.3.12 `src/interactive.rs:715`, `src/app.rs:2032`, `src/platform.rs:2935` 为准，不换框架。
### Must NOT have (guardrails, anti-slop, scope boundaries)
不改账户认证、已接受游戏 supervisor、session 锁或 schema 2 遇到未知格式的拒绝行为；不将 React/CDN 引入产品，不 vendor 或用第三方镜像库；不合并未提交改动，不发布含密钥产物，不推送或执行本计划。本计划审批不是 release 授权。

## Verification strategy
> Zero human intervention - all verification is agent-executed.
- Test decision: Rust 核心测试先行；UI 与行为测试同提交；手动操作由执行代理通过真实 OS 输入完成。离线 fixtures 不用真实 API 或凭据。
- Evidence: <attemptDir>/task-<N>-add-game-native-parity.<ext> (attemptDir = result.currentAttemptDir from await agentToolkit.status() in a JS eval cell after importing agentToolkit with await import(`${env("OMO_AGENT_TOOLKIT_SDK_ROOT")}/sdk.js`), .omo/evidence/ulw/<session>/<goalId>/a<attempt>; outside ulw-loop use .omo/evidence/)

## Execution strategy
### Parallel execution waves
> Two todos share a wave unless one reads what the other produces or both write the same file, generated artifact, schema, port or branch; shared setup (install, codegen, fixture, test server) is ONE todo the others depend on; every edge names its reason.

### Dependency matrix
| Todo | Writes (files, shared state) | Depends on (reason) | Blocks |
| --- | --- | --- | --- |
| 1 | 在注册边界重验版本继承链 | — | 3, 8 |
| 2 | 定义导入审阅数据与来源身份 | — | 3, 5 |
| 3 | 将多版本纯 ZIP 分解为可验证候选 | 1, 2 | 4 |
| 4 | 实现批量独立副本、容量预检和幂等恢复 | 3 | 5, 11 |
| 5 | 精确解析社区项目、文件与官方归属 | 2, 4 | 6, 11 |
| 6 | 限定构建凭据和发行门禁 | 5 | 9, 11 |
| 7 | 对齐版本、加载器目录与最近使用存储 | — | 9 |
| 8 | 统一任务入口、AppBar、编辑 Drawer 与选择行 | 1 | 9, 10, 11 |
| 9 | 交付新建草稿、独立选择页和 OptiFine | 6, 7, 8 | 10, 11 |
| 10 | 统一文件拖放与本地导入页 | 8, 9 | 11 |
| 11 | 交付共享导入详情、选择与批量恢复页面 | 4, 5, 6, 8, 9, 10 | 12 |
| 12 | 本地化、平台证据与发行文档收口 | 11 | F1–F4 |

波次：1/2/7 并行；3/8；4；5；6；9；10；11；12；再并行 F1–F4。任务 6 的子进程环境过滤先于任务 9 的 Patcher 哨兵验收。相同物理文件分支不得并行写；同一已有检出串行落盘。

## Todos
> Implementation + Test = ONE todo. Never separate.
<!-- APPEND TASK BATCHES BELOW THIS LINE WITH edit/apply_patch - never rewrite the headers above. -->
- [x] 1. 在注册边界重验版本继承链
  - Recommended task executor category: deep-high
  - 实施、约束与源码入口：block-launcher/src/game_import/{metadata,discovery}.rs、game_import.rs、catalog/{registration,fingerprint}.rs、resolution/existing/manifests.rs（均在 crates/）。抽取共用的受限本地文档遍历，按根目录＋具体版本标识，逐级核对 id、类型、路径别名、循环、≤16 文档、单份≤8 MiB、总≤32 MiB；发现与最终注册都用，返回结构化原因及出错父 ID。注册事务前对实际读取的链核验身份/摘要；变化返回需重扫，不创建实例。合法标准 inheritsFrom 不要求父版本先注册；依赖不认识的启动格式（包括只用 extends 表达继承）不降级原版，不扫描普通 config 寻找该字段。只注册引用，不执行、不写原路径。
  - Closes: GAP-1。依赖：无。
  - 验收 / QA（未来执行，不是规划实测）：cargo test --locked -p block-launcher --test catalog_registration；扩展现有临时安装：合法父子注册成功、源目录提交前后逐文件摘要相同；发现后替换/移走父 JSON、自环、路径逃逸、超限均不新增条目；原有 Shared/Isolated 路径证据不回退。
  - Evidence: <attemptDir>/task-1-add-game-native-parity.txt（原生交互另附 PNG/录屏、操作序列和实际数据断言）。
  - Commit: Y — 在注册边界重验版本继承链；实现和该项回归一起提交。
  - Execution finding (row 1 scope): `catalog_fingerprint.rs` previously manufactures a candidate before writing its inheritance edge. Build the valid chain before discovery for this fingerprint fixture, preserve the post-registration assertions, and cover changes after discovery explicitly in `catalog_registration.rs`. Verify both integration targets.
  - [x] 复核直接注册夹具并恢复首次设置回归：the independent five-check UI consumer gate in `task-7-gate-attempt-2.md` confirmed real discovery and preserved original persistence assertions.
  - [x] 封住未审阅注册并修正父级加载器判定：independent recheck confirmed all three core fixes (`task-1-gate-attempt-2.md`); UI consumer checks are tracked separately.

- [x] 2. 定义导入审阅数据与来源身份 — 修复后通过独立 macOS ARM64 launcher 核心复验，提交 `4b3b845f`。未做原生桌面或跨平台验收。
  - Recommended task executor category: deep-low
  - 实施、约束与源码入口：crates/block-launcher/src/{game_import.rs,modpack/mod.rs,modpack/archive.rs,modpack/descriptor.rs}。生成共用只读 inspection：kind、原始名称、实际路径或包文件、MC、loader/build、客户端 Mod 数量、分类资源数、覆盖文件摘要、隔离证据、可导入状态/原因、可选项及发布身份。未知≠0，引用源时覆盖项不适用。仅检查许可的目录/ZIP 条目，按规范化路径去重；覆盖内 config 既是资源分类也是覆盖集合，不能累计两个总数；不能证实的 Mod 只报未知，不计任意 jar 为已识别 Mod。只读来源事实与可更改设置分开；只为明确项目/文件身份建立官方外链，不按名猜作者。保留 Prism、mrpack、CF、Plain 各自格式门禁。
  - Closes: GAP-2。依赖：无。
  - 验收 / QA（未来执行，不是规划实测）：cargo test --locked -p block-launcher --lib modpack；真实构造四种小型归档、损坏的标记归档、不含作者的本地包与外部游戏；检查准确/未知/不适用、必需项不可取消、错误标记不回退 Plain，原文件不变。
  - Evidence: <attemptDir>/task-2-add-game-native-parity.txt（原生交互另附 PNG/录屏、操作序列和实际数据断言）。
  - Commit: Y — 定义导入审阅数据与来源身份；实现和该项回归一起提交。
  - [x] 统一归档审阅与提取的路径规则：独立复验见 `task-2-reentry-gate.md`。

- [ ] 3. 将多版本纯 ZIP 分解为可验证候选 — 任务 1、2 已在本地提交。
  - Recommended task executor category: deep-high
  - 实施、约束与源码入口：crates/block-launcher/src/modpack/{plain,archive,mod,descriptor}.rs。仅单游戏根的纯 ZIP 进入版本枚举；标准格式标记优先，多根/歧义/不安全条目拒绝。复用同一策略验证归档内继承，不能依赖父版本也被勾选。稳定标识=整包 SHA-256＋验证后根路径＋版本文档路径（不是同名、目标版本对或列表顺序）；单候选进单个审阅，多候选进同一批量页；坏项可查看、不可提交，零有效项不写入。无明确版本树的旧 Plain 手动配置路径保留；检查元数据，不执行脚本。读取有界且不预解压整个包到用户目录。
  - Closes: GAP-3。依赖：1, 2。
  - 验收 / QA（未来执行，不是规划实测）：cargo test --locked -p block-launcher --lib modpack::plain；造 base、两个同 pin 不同 id 的子版本、一个缺失父版本，预期 4 行 3 可选；互换 ZIP 条目顺序不改映射；标准 pack 内含 versions/ 也不拆。
  - Evidence: <attemptDir>/task-3-add-game-native-parity.txt（原生交互另附 PNG/录屏、操作序列和实际数据断言）。
  - Commit: Y — 将多版本纯 ZIP 分解为可验证候选；实现和该项回归一起提交。
  - 核心已通过独立复验；22 文件清单及两个混合 UI 文件的四处任务专属变更已通过只读提交预检。未暂存，待本地提交确认；不代表原生页面验收。
  - 后续桌面只读候选审阅已通过独立无头复验：11 项测试、桌面测试目标类型检查与生产库严格 Clippy。见 `task-3-readonly-desktop-review-runtime-regate.md`。原预检不涵盖这批新增变更；Linux ARM64、Windows AMD64 原生验收未完成。
  - 原生验收使用包含任务 8 已修复导航的后续干净版本，`31ec17b` 只作历史对照。目前尚无满足该条件的版本。历史导航虽可有限重放，但会在详情弹出前处理捷径返回，不能直接叠加任务 3；见 `task-3-row8-original-receipt-replay.md`。组合后须复验两个实装返回按钮、各自的入口回退、独立退出及保存保护。
  - 以 `4b3b845f` 为基线的导航、启动器和桌面预览组合已通过独立源码复核：44 个独立路径、228 个分层编辑，可逆且排除批量写入。见 `task-3-clean-desktop-increment-code-gate.md`。这是内存重放证据，不是干净提交或构建结果；23 项 UI、15 项 launcher 定向回归及原生验收尚未执行。
  - 当前工作区的离线定向复验确认：被阻止的单候选不能改走手工目标，归档字节变化会中止提取，准入后取消不建立提取目录。另一个入库副作用用例在启动前遇到链接器缓存权限拒绝，未运行；见 `task-3-current-archive-boundaries-gate.md`、`task-3-current-archive-no-write-gate.md`。这些不是 44 文件组合的运行证据。
  - 本轮获准的 `Block-native-qa` 隔离检出中，44 文件组合已通过独立磁盘校验及 34 项定向离线测试（13 项 launcher、21 项 GPUI；含任务 8 的导航、退出、保存保护及会话消息顺序）。另见 `local-qa-row-3-archive-completion-gate.md`、`local-qa-row-8-persistence-session-runtime-gate.md` 等账本回执。此前权限拒绝的入库副作用用例未重试；原生验收仍未完成。

- [~] 4. 实现批量独立副本、容量预检和幂等恢复 — blocked by 3
  - Recommended task executor category: deep-high
  - 当前格式策略（用户确认）：Block 自有的批量操作记录仅支持当前格式，不兼容或迁移旧格式；不支持的版本明确拒绝恢复，保留原记录及游戏数据。此策略不改变 Minecraft 存档或标准整合包的导入规则，也不证明旧版本程序会遵守新版写入边界。
  - 实施、约束与源码入口：crates/block-launcher/src/{library.rs,modpack/initialize.rs,modpack/descriptor.rs,catalog/storage.rs} 及 library/pack_tests.rs。在管理区（不改 catalog schema 2）以版本化、无凭据的操作清单记录整包摘要、每项 UUID、源路径、已选目标和阶段；原 ZIP 不保留整包备份。共享游戏目录内容为每个应使用它的选中版本复制独立副本；有已证实独立目录的候选采用自己的目录。用现有导入白名单扩展受限版本局部内容，不导凭据/绝对路径/脚本。不覆盖或合并冲突源，冲突行在确认前阻止并指明路径。计入每项解压后大小和 staging 峰值、保留现有条目/膨胀限制、处理运行中 ENOSPC。各子项独立发布、锁、初始化与提交；取消只停未提交工作。成功保留、Pending 不可启动、未开始不建实例；重启核对操作记录及 catalog，不凭孤目录复活已删除游戏。相同字节改名可续，不同字节必须重审。
  - Closes: GAP-3。依赖：3。
  - 验收 / QA（未来执行，不是规划实测）：cargo test --locked -p block-launcher --lib library::pack_tests；A/B/C 选 2 个共享目标，准备后同源世界各自独立、修改 A 不影响 B；注入容量不足、发布后中断、确认后换包，验证先预检/无覆盖、两次重试无重复实例、原 ZIP 与已玩存档不变。
  - Evidence: <attemptDir>/task-4-add-game-native-parity.txt（原生交互另附 PNG/录屏、操作序列和实际数据断言）。
  - Commit: Y — 实现批量独立副本、容量预检和幂等恢复；实现和该项回归一起提交。
  - 独立输出预算和逐卷峰值计算已复验，尚未接入导入流程。实际卷识别、容量采样、批量复制和重启恢复未验证；见 `task-4-output-budget-gate.md`、`task-4-volume-peak-gate.md`。
  - 确认记录写入保留底层系统错误，永久回归已通过独立 macOS ARM64 定向检查；见 `task-4-confirmation-write-errno-regression-gate.md`。通过进程文件大小限制验证的是 `EFBIG`，不是 `ENOSPC`，未改变记录格式或入库权限。
  - 私有暂存失败测试也已独立通过：父测试要求受限子进程实际匹配并通过一项，确认部分暂存清理且原 ZIP 与先前的私有暂存不变；见 `task-4-staging-child-count-gate.md`。普通设置与目录写入串行化未实施：只加锁会阻塞 GPUI，后台保存还需要首设和整合包确认明确拥有等待状态；见 `task-4-config-save-ui-continuation.md`。
  - 已确认的候选文件规则：多版本 Plain ZIP 在候选 `config` / `saves` 中保留无法识别的文件，按候选专用规则排除已识别的脚本和可执行文件；保留不等于验证文件安全。用于来源判定和预算的文件清单必须采用同一规则。普通 Plain 与标准整合包行为不变。规则已在只读候选审阅中接入并独立复验，见 `task-4-production-review-gate.md`；正式批量写入仍未接入。

- [~] 5. 精确解析社区项目、文件与官方归属 — blocked by 4；任务 2 已提交。
  - Recommended task executor category: deep-high
  - 实施、约束与源码入口：crates/block-launcher/src/modpack/{curseforge,mrpack,prepare,descriptor}.rs、library.rs 和已有下载/Store 边界；增加仅服务此功能的 provider 模块，不让 UI 拿 Key。CF GET /v1/mods/{project}/files/{file} 验两个 ID、状态、可信文件名/大小/哈希、允许的 URL；pending 与声明分开，下载后对原身份验证。CF API 无有效 downloadUrl 或明确分发受限且有可信 SHA-1 时查询 Modrinth /v2/version_file/{hash}?algorithm=sha1（批量可 /version_files）；枚举 files[] 匹配原摘要与长度，不能用 primary、名称或相近版本。项目归属需可核对的官方关联（如交叉项目链接或共同的作者控制上游仓库）；证据不足退手动，不凭同名认定。401/超时/5xx 作为凭据或网络错误，不等于作者拒绝。缺失必需文件可恢复 Pending；可选可取消。手动文件必须经可信哈希校验。CF 包自身由已知项目+文件记录或 fingerprint 命中后再核整包字节哈希与大小；mrpack 整包 SHA-512 查版本→项目→成员，按角色展示，不能拿依赖作者/上传者冒充整包作者。公开 HTTPS 链接限项目页，未知不显示。
  - 任务收尾契约：`modpack/prepare.rs`、`descriptor.rs::has_missing_selected`、`library.rs` 与下载 Store 共用任务 4 的操作记录。只把可自动获取的选中项入下载队列；可下载项全部完成后，若仍缺必需或已选项，持久化 `待补件`，不是已完成或网络失败。网络失败走原重试；未选可选文件不计数。重启从管理区操作记录重建任务，关联原 UUID，不从 UI 内存猜测。清单只存声明身份、可信大小/摘要、已验证 Store 引用和阶段，不存凭据。没有可信摘要的 ID-only 行明确为「无法校验，重试获取元数据」，绝不按文件名放行。对本地文件流式验证，成功原子绑定；重复文件幂等，崩溃后重验已写项，最后一项恢复原安装流程；最终发布成功才标已完成。对所有已选择且有可信清单的依赖使用同一发布门禁，不区分自动或手动获取：CF 按精确文件记录的长度与可信摘要，Modrinth `.mrpack` 按 `files[]` 声明的相对路径、`fileSize`、SHA-1 和 SHA-512（两者都必须相符）。对于这些文件，在 `prepare.rs` 的 `copy_overlay` 完成之后、stage 发布为 baseline 之前，按可信相对路径、大小与摘要验证 stage 中实际将发布的普通文件；拒绝缺失、路径类型冲突与同路径异内容。复用既有 baseline 时也须与已验证的 stage 一致。不覆盖旧 baseline/玩家文件，不把冲突标 Ready；保留已验证的 Store 对象，提示归档覆盖冲突而非让玩家重复补同一件。配置等非声明依赖路径仍遵循正常 overlays 顺序。新增 `.mrpack` 回归：清单选中 `mods/a.jar`，已验证的原件被 `client-overrides/mods/a.jar` 的等长不同内容替换时，拒绝发布 baseline，不得写 Ready；对照包只覆盖未声明的 `config/example.toml` 时，配置保留覆盖值且已选依赖最终双摘要匹配，可正常完成。核心回归：正确手动件 + 同路径等长异摘要 override → 发布失败且原 UUID 不为 Ready；同内容覆盖 + 独立 config 覆盖 → 成功且最终字节正确。
  - Closes: GAP-4。依赖：2, 4。
  - 验收 / QA（未来执行，不是规划实测）：离线先写 cargo test --locked -p block-launcher --lib modpack：模拟精确 CF 成功、401、429、受限回退命中非 primary 文件、归属不明、SHA/size 不符、两个同名不同文件、手动恢复、作者查失败不阻塞导入；记录去敏断言，禁止真实 Key 入 fixtures。
  - 供任务 11 消费的离线契约（本计划要求实现的 QA 工具，不是现有命令）：`cargo run --locked -p block-launcher --example seed_cf_recovery -- --data-dir "$QA_ROOT" --fixtures "$QA_FILES"`。在 examples/ 下提供隔离 seed 工具，只允许显式新建/空 QA 根；先用 Locations 设置、读回规范化的独立 `$QA_ROOT/games`（见任务 9 的隔离前置），再写依赖缓存；以固定无效凭据和 loopback 模拟官方 API（精确 990001/9900011，受限 URL、可信 SHA-1 和长度），经任务 5 的真正 resolver 与正式 verified metadata cache 写入该测试库；不改桌面信任根，不增加产品 CLI 后门。生成 ID-only `curseforge-blocked.zip`（沿用 scripts/modpack-fixtures.py）、`bad/example.jar` 与 `good/example.jar`（等长同名不同字节，正确文件摘要匹配模拟官方记录），以及断言用 manifest。禁用远端/结束 mock 后，从同一个 QA 根读取记录确认脱机可用；原封包不含可信摘要，空库负对照不能验证任一文件。若现有 cache 不支持重启离线读取精确 ID/非 URL metadata，在任务 5 完成这个受限的 schema/读写契约；不得把地址/Key 写入文件。
  - 扩充同一 seed：另生成一个不同摘要的必需项、可自动下载的对照项和未勾选可选项，落盘真实 resolver 产出的可信元数据；生成 `second.jar` 与原夹具并列。用预置已验证 Store 条目模拟自动下载收尾，避免普通 UI 启动时依赖公网；核心端另用 loopback 统计已完成资源重试不重新请求。
  - Evidence: <attemptDir>/task-5-add-game-native-parity.txt（原生交互另附 PNG/录屏、操作序列和实际数据断言）。
  - Commit: Y — 精确解析社区项目、文件与官方归属；实现和该项回归一起提交。

- [~] 6. 限定构建凭据和发行门禁 — blocked by 5
  - Recommended task executor category: deep-high
  - 实施、约束与源码入口：检查 Cargo/现有构建脚本、.github/workflows、block-launcher provider HTTP 客户端。运行时 CURSEFORGE_API_KEY 非空优先，再用显式构建注入的默认值；仅可信手动/受保护发布任务可读取 Actions Secret，本地开发可显式传入；普通 CI、fork PR 默认无 Key。不读取任意 cwd 的 .env、不设密钥设置页或代理。产物中嵌入值等同可提取；公开发行前须有针对 Block 的分发授权记录，否则仅发无内嵌构建。API 凭据只用于精确 HTTPS api.curseforge.com 和官方合约需要的 edge.forgecdn.net，其他主机不携带；拒绝不安全跳转，每跳重新判定，不把 Key 写入 URL/日志/包元数据/附件。轮换靠新构建及运行时覆盖，限制带 Key 构建的缓存和产物访问。
  - Closes: GAP-4。依赖：5。
  - 验收 / QA（未来执行，不是规划实测）：使用哨兵值构建无 Key、编译注入、环境覆盖三组合，离线注入 transport 记录仅 hostname 和是否匹配哨兵；经 API→非授权目的地不得有头；拒绝 HTTP，手动获取仍可用；对 git diff、测试输出和 fixture 扫描不出现哨兵以外的凭据。真实 Key 不是 CI 验收依赖。
  - 复审强制场景：环境边界：crates/block-launcher/src/execution/command.rs::process 在 .envs 后显式移除 CURSEFORGE_API_KEY；同时拒绝任何大小写变体的显式环境覆盖，并在 install/neoforge.rs 的 Java/安装器 spawn 及所有派生游戏/安装器边界复用过滤，保留原有 MICROSOFT_CLIENT_SECRET 过滤。测试进程仅设置无效哨兵，真实子进程只返回键是否存在的布尔结果；provider 能用运行时覆盖、游戏和安装器都不可见，结果不打印环境。
  - Evidence: <attemptDir>/task-6-add-game-native-parity.txt（原生交互另附 PNG/录屏、操作序列和实际数据断言）。
  - Commit: Y — 限定构建凭据和发行门禁；实现和该项回归一起提交。

- [ ] 7. 对齐版本、加载器目录与最近使用存储
  - Recommended task executor category: deep-low
  - 实施、约束与源码入口：crates/block-launcher/src/{manifest,install/fabric.rs,install/forge.rs,install/neoforge.rs}、crates/block-ui/src/{runtime/engine.rs,games/game_wizard.rs,settings}。原版不发加载器请求；Fabric v2/Quilt v3 按游戏版本；Forge 官方 Maven 精确游戏版本+promotions，NeoForge 官方 Maven，1.20.1 用历史 artifact。latest/recommended 针对整个兼容目录，过滤不重算，稳定≠推荐；缺证据不标官方推荐或稳定，Quilt 不假定第一项最新。确定顺序用已有版本比较器并处理 prerelease；仅已知发布构建展示相应标签。MC 发布日期用 releaseTime。用有默认值的可选偏好字段存最近三项，创建成功后去重移前；浏览/取消/安装包导入不写。固定发行预设 26.3，普通目录刷新不改它；创建前仍走真实支持/平台门禁，不宣称能启动。
  - Closes: GAP-5。依赖：无。
  - 验收 / QA（未来执行，不是规划实测）：cargo test --locked -p block-ui --lib game_wizard；持久化偏好重新加载，确认创建第 4 项挤出最旧，失败和取消不改；乱序 Quilt、Forge recommended != latest、过滤只剩旧项、delisted build、切换后旧结果迟到分别验证。
  - Evidence: <attemptDir>/task-7-add-game-native-parity.txt（原生交互另附 PNG/录屏、操作序列和实际数据断言）。
  - Commit: Y — 对齐版本、加载器目录与最近使用存储；实现和该项回归一起提交。
  - Execution follow-up (row 7 scope): complete the fixed preset at the shared first-run label/action owner only where existing user hunks can be preserved. Cover loading, refresh and unavailable-catalog behavior, confirm uncommitted user changes remain intact, and capture the displayed date and Forge-filter evidence. A live catalog whose first version happens to be 26.3 does not prove the preset.
  - [x] 修正加载器标签依据并保留取消前状态：Forge 精确匹配官方提升且正确排序同基础版本的预发行，Quilt 未知不得误标为预览，取消编辑后恢复已接受的标签并继续拒绝过时响应；独立复验见 `task-7-gate-attempt-2.md`。
  - [x] 恢复导入不更新最近记录的测试证明：成功端使用真实发现候选并保留原有落盘及最近记录断言；独立复验见 `task-7-gate-attempt-2.md`。
  - Linux ARM64 已独立验证目录不可用时的 26.3 Vanilla 预设、草稿焦点和未保存时无实例落盘；见 `task-7-linux-arm64-preset-native-gate.md`、`task-7-linux-arm64-unsaved-draft-disk-gate.md`。Windows AMD64 桌面验收、目录已加载时的原生显示以及 ZIP 成功安装后的最近记录仍未验证；`task-7-pack-import-recents-admission-gate.md` 只覆盖引擎入库后预期失败。
  - 当前向导源码上，两项 macOS ARM64 定向 GPUI 测试独立通过：版本页使用 `releaseTime` 而非更新时间，Forge 筛选不重新分配「最新／推荐」标签。见 `task-7-catalog-render-current-gate.md`；不替代目录已加载时的原生验收。
  - 独立源码复核确认可从 `4b3b845f` 提取 14 个文件、56 个改动块，涵盖预设、目录和最近记录。普通 ZIP 失败回归另依赖任务 3 的启动器选区，不依赖桌面预览；见 `task-7-clean-increment-code-gate.md`。启动器的离线 `Ready` 夹具已通过（`task-7-ready-zip-launcher-gate.md`），但未验证成功桌面安装后最近记录不变。
  - 当前工作区三项 Quilt／Forge 提供方回归独立通过，覆盖未知稳定性、数字预发行排序及缺失正式推荐构建不回退到预览；见 `task-7-current-provider-ranking-gate.md`。执行的是本地夹具，不是干净源码组合、线上提供方或原生平台的验收。

- [ ] 8. 统一任务入口、AppBar、编辑 Drawer 与选择行
  - Recommended task executor category: visual-engineering
  - 实施、约束与源码入口：crates/block-ui/src/{navigation/navigation.rs,navigation/page_host.rs,navigation/shell.rs,navigation/actions.rs,setup/first_run.rs,overlays/drawer.rs,controls/action_list.rs}。PageSpec 拥有 first-run/normal 共用任务身份；首次点击游戏时已发现已有游戏才开快速 Drawer，不因晚到扫描抢焦点；仅整合包走普通首屏。快速首页 ×/Esc 只收起、回设置总览，手动添加进共用 Wizard；只读详情左上返回恢复焦点。AppBar 全窗口几何居中，左 ‹ 步退、⌄ 整体退出；真正提交的原子步骤不允许离开，保留原生防脏退出、窗口关闭和 supervisor 合约。字段 Drawer ×/Esc 丢弃局部草稿，应用写回并还焦。ActionRow 两侧及 checkbox 按整行垂直居中；保留 keyboard role/name。移除 selection_card 须等两个旧调用迁完，不能移除基础 Radio/Checkbox 或其他只读卡片。
  - Closes: GAP-1。依赖：1。
  - 验收 / QA（未来执行，不是规划实测）：cargo test --locked -p block-ui --lib first_run；覆盖晚到扫描/单实例不强加选择、关闭不导入、原子提交与脏草稿、再进入；原生桌面 首设→快速详情→返回→×，核对总览与焦点；日常二级页 ‹ 和 ⌄ 落点不同。
  - `overlays/drawer_page.rs::DrawerPages` 拥有快速导入页栈，发现→详情→Java 原因及发现/详情→导入前确认均 push，返回 pop 到实际来源和原 Tag；根才 dismiss。复用接受过验收的 Drawer 外壳、焦点捕获及原生 280ms 水平轨道，不新开 Sheet，不给正常 auto 多一次确认。QA：详情点 Tag 后立即返回，再进入，原速录屏应从当前偏移反向；Esc 回原行、关闭回入口；减少动效直接切页，不用它替代正常动效证据。
  - 首次设置恢复接口：`setup/first_run.rs::handle_first_run` 的 `Continue`/`Prepare` 不再将所有 PendingPack 交给 `resume_pack_import`。为任务 11 提供从设置总览进入任务页并原路返回的导航动作，只传已持久化的操作/实例身份；保留 `navigation/actions.rs` 对首次设置 Downloads Drawer 的限制，不借用 Skip/Finish，也不另造补件页。
  - Evidence: <attemptDir>/task-8-add-game-native-parity.txt（原生交互另附 PNG/录屏、操作序列和实际数据断言）。
  - Commit: Y — 统一任务入口、AppBar、编辑 Drawer 与选择行；实现和该项回归一起提交。
  - [x] 复核任务导航退出与草稿保留行为：通过实际 GPUI 控件及复验；原生验收另记。
  - [x] 阻止原子保存期间关闭窗口或退出：独立验收确认保存结果送达前拒绝，保存完成后恢复正常行为。
  - [x] 验证现有导入抽屉的编辑和焦点契约：现有 DataPolicy Drawer 的丢弃、应用、焦点与动效通过独立 GPUI 复验；不代表后续详情和实机验收。
  - [x] 验证选择行整行居中并保留原有语义：独立 GPUI 复验通过；现有单选、多选、只读 Card 和普通 ActionRow 不需改动。极端滚动焦点与原生验收未覆盖。
  - [x] 厘清快速审阅与恢复入口的可交付边界：现有发现数据支撑只读详情；Java 原因和确认需共享兼容判断，缺件恢复需持久化决策和实际任务页。保留现有压缩包恢复。
  - [x] 实现快速发现详情与原位焦点返回：实现方 GPUI 检查通过；独立复验与原生证据另记。
  - [x] 独立复验快速详情与原有导入行为：早先快照通过 234 项定向检查与 3 项额外回归；补测后当前快照通过 8 项精确复验。仅 GPUI，非原生验收。
  - [x] 补验第二个候选项显示自身详情：点击两项并比较资源路径行的实际换行高度，可检出总是显示首项；不验证路径逐字相同。保留动效和焦点断言。
  - 点击根层 × 后恢复「游戏」入口焦点已通过减少动效 GPUI 复验，见 `task-8-root-close-focus-gate.md`。Linux ARM64 的六文件实机补丁已独立验证可逆，但未传输或应用；仍需确认独占检出和经授权的正常动效录制路径，见 `task-8-quick-details-linux-live-preflight.md` 与 `task-8-motion-recorder-readiness.md`。

- [~] 9. 交付新建草稿、独立选择页和 OptiFine — blocked by 6
  - Recommended task executor category: visual-engineering
  - 实施、约束与源码入口：crates/block-ui/src/games/game_wizard.rs、setup/library_location.rs、controls/form_select.rs、runtime/engine.rs 与 event 接收器。首屏：使用快速配置/新建游戏/导入游戏；快捷预填原版固定 26.3、独立目录、无 OptiFine，不立即创建。新建名称/MC/Mod 加载器/OptiFine/隔离策略同组列表；名字与策略走字段 Drawer，不变更已有数据。保留原生已有外观/运行/库位置设置为次级入口。MC 页：正式/快照 segmented TabBar，搜索图标在 Tab 下；主要列表不重复标题；最近 3/精确优先/跨类提示；行显示粗体 id、发布日期；切 tab 不自动选择。Loader 页当前 MC、原生 GPUI Kit 0.10.0 Select（Block form_select），类型原版/NeoForge/Fabric/Forge/Quilt；非原版才显示版本搜索及构建，最新/推荐可共存、不可点击、显示稳定性。WaitRing 14px；缓存同键保留，首次无结果禁用确认，失败重试，空结果≠失败；旧 generation 不得覆盖。两种页面只有底部使用才提交，返回撤销。OptiFine 只为原版/Forge 开放，Forge 校验具体 build；其他三者给不同禁用原因，独立页官网→单 JAR drop/chooser→校验→应用；换 MC/loader 不保留失效组合。OptiFine 的选择、校验、应用到草稿、返回及取消均不得为该 JAR 启动 Java 或执行其代码。仅在最终明确点击「创建游戏」后，安装阶段才允许对同一已校验内容运行原有 optifine.Patcher；并非启动游戏，也不得自动执行任意 JAR main。
  - 运行目标先于 Java 控件：在共享 `block-launcher/src/resolution/{platform,recipe,runtime,resolver,existing,azul}.rs` 与实际执行前校验处分开 Host 与有效 Guest Target；CLI 和桌面同源。按 `docs/add-game-compatibility-copy-review.md` 六主机矩阵：Windows 11 ARM / 可用 Rosetta 的 Mac 在支持日期前仅 AMD64；Windows 10 ARM 不给通用 AMD64，Java 8 产品限制优先；Linux ARM 只走受支持的 ARM 原生或既有适配；未来 macOS 无可用转译不承诺可启动。支持日起不因少独立 ARM classifier 额外发请求标黄。可原生的 Mac 手选 AMD64 时整条路线改 AMD64 并提示 Rosetta，非只换 JVM；Rosetta 缺失只引导玩家主动安装。详细清单按正常解析/准备读取，并把同一 target 用于 Java、库规则、natives 选择、解压/缓存键、命令及启动前复查；不得把 ARM 和 x64 本地库混用。现有 `Target::validate_execution` 在 preparation 中严格要求主客同构。仅放行经探测且产品允许的同 OS ARM64→AMD64 对；不要删除该守卫或信任序列化 recipe.target。Install/Repair、Registered 归一化、OptiFine/loader installer、缓存及已存计划重放均须重验 host/guest/JVM/natives，并在实际目标为 x64 时关闭 ARM 专属替代。失败保留原生路径；未验证可执行转译的主机不得将生成 x64 plan 显示成可启动。展示“此版本在 Block 中使用 AMD64”而不虚称该版绝无 ARM64 二进制。
  - 独立 Java 页复用于新建和可编辑导入；只读详情用同一 resolver 的摘要。发现候选为已知安装、用户选入位置和受管运行时，不扫全盘；识别 release、可执行文件及 OS/架构/主版本，单有不可验证文件不许应用。自动排序按精确主版本/系统/目标架构筛选，本机内取数值版本最高（同分按规范路径稳定排序），再用已校验组件缓存，最后按实际可得来源下载；复用已有 Mojang 官方 manifest 与 ARM Azul SHA-256 fallback，不写死 Linux ARM 的“Mojang”。选择页只存草稿，确认才准备。提交/启动前重验失效路径；已配置 Java 不可用显示红并提供重选，自动可取得不标红；仅硬启动阻断允许确认后只登记，父链/来源安全失败不得登记。Java 标签只讲 Java，游戏列表不让黄色遮盖真实硬阻断。
  - 核心 QA：`cargo test --locked -p block-launcher --lib` 加跨平台矩阵表驱动，使相同输入在新建/注册预检/已有实例与 CLI 得到相同路线。测试同时存在两套架构、两个同主版本不同补丁、只有缓存、缺缓存、主版本不符、手动 JVM 消失。桌面操作：Java 页分别选自动与本机/拖入安装目录，返回不保存、应用后才改行；详情点 Tag 只看原因。Windows 11 ARM64 与可用 Rosetta Mac 用专用库跑 1.18.2 AMD64 Java 17，记录实际 Java 架构、native 路径、进入菜单和正常退出；不据空设备、模拟主机或菜单推断游戏内玩法。该环境无图形/转译时如实 blocked。
  - Closes: GAP-5。依赖：6, 7, 8。
  - 验收 / QA（未来执行，不是规划实测）：cargo test --locked -p block-ui --lib game_wizard；运行 --scenario wizard-setup → 版本页输入 1.20 → 正式/快照→返回/应用 → Loader 下拉 Arrow/Enter；仅验证导航、焦点和模拟草稿；wizard-loader-error 只验错误态。真实文件选择与创建仅按下面普通启动执行。
  - 原生隔离前置（任务 9、11 和 F3 共用）：分配本次测试专用、绝对路径的 `$QA_ROOT` 与 `$QA_FILES`。首次普通启动前将 `$QA_ROOT/block.toml` 的 `[storage].library` 显式设为 `$QA_ROOT/games` 的规范化绝对路径（不是含 `$QA_ROOT` 的字面字符串），建立并核对目录。用 storage::acquire / Locations::load、validate、save 保存，不覆盖其他段；给任务 11，由任务 5 的 seed 在原本要求的空 QA 根**先**完成这一配置再填充数据，不要预置文件破坏其空根前置条件。创建/导入前读回 `Locations::load(root)?.validate(root)?.library(root)`，须等于预期绝对库，游戏数据及 cache 不得落到真实用户目录，否则终止；首次设置中不得改为 Global/Portable。重启后核对 catalog 中所有本次 Managed 实例真实资源/游戏路径均在受控路径内，结果附规范化路径对照。`--data-dir` 本身不是隔离库的证明。
  - 复审强制场景：补充持久化验收：--scenario wizard-setup 仅用于交互与焦点，lib.rs:634–654 此模式无 Engine，不能证明创建。以 `target/debug/block --data-dir "$QA_ROOT"` 普通启动（无 --scenario，独立临时库），完成设置后拍 catalog 与偏好基线。以 Minecraft 1.21.1 原版为目标，使用测试者合法取得的官方匹配/错版 OptiFine JAR，不下载、提交或分发测试用 JAR。先用文件选择器选错版，必须拒绝且外层草稿不变；选匹配文件后返回放弃一次，再选同一文件并点“应用”，只有此时外层行显示匹配构建。记录文件摘要和运行二进制身份，不保存 JAR；缺少已授权文件须记 blocked 而非用 scenario 代替。在验证前以任务专属进程启动记录器或 OS 进程事件跟踪覆盖完整启动树（过滤此次 launcher PID 的后代并保留时间、类名与退出码，不保存敏感参数）。重复选择→校验→应用→取消整个向导，断言该流程 Java/Patcher 启动数为零且没有新实例；重开重复选择和应用，在观察到最终创建动作之前仍为零；随后点击「创建游戏」，对确需打补丁且未命中缓存的独立测试库断言只在此动作之后出现 `optifine.Patcher`，比对输入摘要与所选官方文件，游戏主进程未启动。安装器包括 optifine.rs 的 patch 子进程须使用任务 6 的环境过滤，以无效哨兵验证；不要为验收运行未经验证的任意 JAR。随后核对该版本创建结果，关闭同一进程后原命令重启；核对一条新实例、正确 MC/Loader/目录策略以及最近使用首项。再次选择另一版本但取消，关闭重启，实例 ID 集和最近记录均不得变化。两次持久化快照和对应窗口截图随任务取证；不要求把一次创建当作成功启动游戏。
  - Evidence: <attemptDir>/task-9-add-game-native-parity.txt（原生交互另附 PNG/录屏、操作序列和实际数据断言）。
  - Commit: Y — 交付新建草稿、独立选择页和 OptiFine；实现和该项回归一起提交。

- [~] 10. 统一文件拖放与本地导入页 — blocked by 9
  - Recommended task executor category: deep-high
  - 实施、约束与源码入口：crates/block-ui/src/games/{import_games,modpack_import,game_wizard}.rs，先用 gpui-pre 0.3.12 的 ExternalPaths / on_drop<ExternalPaths> 对应 API（以本机 registry 签名为准）。保留原有 block-drop/src/lib.rs 的 authlib 文本事件；不复活废止的外部拖放窗口路由，不 vendor GPUI。整合包标题上方单文件 drop；选择其他文件走同一个检查入口，.zip/.mrpack 初筛后真实解析；OptiFine 仅 JAR。拒绝目录、复数、其他扩展名、区外 drop，不增加选目录入口；解析有取消/失败/恢复，文件名不是身份。发现同目录包是手动导入页的后台操作；只在已批准的发现根/Block 应用旁读取有界候选，不扫整机。Linux ARM64/Windows 实际 OS 文件拖动（非仅模拟事件）；如注册表后端不支持目标路径，记录阻塞，不绕开现有禁令。
  - Closes: GAP-1。依赖：8, 9。
  - 验收 / QA（未来执行，不是规划实测）：cargo test --locked -p block-ui --lib modpack_import；实机把同一 mrpack 拖入与文件选择各一次，二者进入相同审阅且未写 catalog；目录、多文件及非包报错；拖入区外不触发，另运行 `cargo test --locked -p block-drop --lib quick_link_payload` 验证原有文本解析。普通桌面账户→添加服务器，向现存地址输入框粘贴 `authlib-injector:yggdrasil-server:https%3A%2F%2Fa.example`，核对框内输入及其现有校验反馈，不保存、不登录、不依赖远端成败；不要求 Authlib 原生文本拖放，禁止恢复 external-drop-window-routing。
  - Evidence: <attemptDir>/task-10-add-game-native-parity.txt（原生交互另附 PNG/录屏、操作序列和实际数据断言）。
  - Commit: Y — 统一文件拖放与本地导入页；实现和该项回归一起提交。

- [~] 11. 交付共享导入详情、选择与批量恢复页面 — blocked by 4, 5, 6, 9, 10
  - Recommended task executor category: visual-engineering
  - 实施、约束与源码入口：crates/block-ui/src/games/{import_games,modpack_import}.rs、runtime/{engine,events}.rs、navigation/{actions,navigation}.rs。单个已有游戏可编辑策略、联动显示真实路径；来源风险明确确认，源路径不可随意编辑。批量入口右侧“批量添加”，下页默认选全部可用；左 checkbox 与右详情按钮独立可聚焦，返回不丢选择，零项禁提交；不可导入行可看具体原因不计数。快速抽屉只算可直接添加的已有游戏，详情只读。包/游戏共享“查看游戏导入详情”、副标题 名称 · 类型；游戏信息含路径/文件、MC、Mod 加载器、Mod 数量、其他资源、覆盖资源、隔离；单个包可编辑实例名、声明可选项及仅确需的 Plain 启动目标。编辑均用 Drawer、只读不画箭头。已证实来源展示发布信息→官方发布页/在官方发布页支持作者、作者或项目团队行就地等待/失败不阻塞；文件未知不能伪造链接。普通 ZIP 多版本分支复用批量页和逐项只读详情。提交真实进度、取消/部分失败/重启，绝不照搬 HTML 定时成功。完成时删除不再使用的 selection_card 包装，保留风险和策略功能。
  - Closes: GAP-2。依赖：4, 5, 6, 8, 9, 10。
  - 验收 / QA（未来执行，不是规划实测）：cargo test --locked -p block-ui --lib import_games；正常/可选/未知策略/损坏继承/包作者迟到/批量查看未勾选项后返回/取消安装/重启重选包；在真实 UI 确认已排除项无 catalog 条目、成功来源名不被实例重命名写回 ZIP。
  - 共享详情的 MC 行之后显示「Java 运行时」；快速/批量只读，手动可改，风险/不兼容 Tag 可单独点击，正常无 Tag。
  - 日常补件主入口是 `games/downloads.rs` 的原任务行；首次设置直接复用同一补件页，不开放整个下载抽屉。日常入口由任务列表发起，`runtime/tasks.rs` 将同一持久 operation 投影到导航；不是 review 内的逐行选择器。点「待补件 · 缺少 N 个文件」打开单页：副标题说明整合包所需的部分文件无法自动下载；一个多文件拖入区、一个全宽 Primary「选择文件…」、一个 ActionMenuList。行标题用文件名，副标题用可核实的类型/Mod 名/版本，未知不编造；右侧红叉「缺件」或绿勾「补齐」。选择和拖入复用同一 intake，GPUI `PathPromptOptions` 文件、多选、禁目录；错内容 Toast 拒绝，不重置已补行；关闭不取消任务。普通导入拖放仍严格单文件。
  - QA：执行任务 5 的 seed，再普通启动 `target/debug/block --data-dir "$QA_ROOT"`，导入 `curseforge-blocked.zip`，自动阶段后任务待补而非已完成。从任务选择同名错内容拒绝，拖入正确第一件，重复选择不增计数；关闭并重启，仍为同 UUID/operation、已补行保留；多选第一件与 second.jar，全部通过后仅原任务完成。本例只断开 CF / Modrinth 文件服务，不要求基础游戏全程离线。普通桌面使用正常 Store，允许任务所选基础版本、Java、加载器从既有官方渠道获取；保留去敏请求分类及 install_target 成功证据，基础下载失败只标此场景 blocked，不得宣称补件端到端通过。对照请求记录确认补齐时没有重新请求已满足的 CF 内容；同一 UUID 在 catalog 的 InstallStatus 读回 Ready，任务不再待补且只出现一次；重启读回仍 Ready，核对最终 baseline 的 CF 文件大小与摘要，不仅仅检查清单剩余 0。断言无第二实例、已完成资源未重下、来源归档摘要不变。对照用 ID-only 无可信元数据 fixture 只显示待获取元数据，不能凭名字提交。操作录屏/截图、Toast、任务持久状态和退出码入 task-11 证据。
  - 首次设置与日常恢复共用一份判定：从持久记录重建准确的操作 UUID、实例 UUID 和下一步；已暂存导入内容且只待依赖 → 「继续导入」直达本任务补件页，取消返回设置总览且不结束 onboarding；确实需要原归档 → 重新选择并验证原包摘要，再续原操作，不另建实例。不得按通用 PendingPack 状态一律重选 ZIP。任务 4/5 必须在第一次进入待补件前，将足以重建所选清单的经过验证的 inspection/descriptor、来源摘要及已提取 overrides 固化到受管理实例中，再原子提交该阶段。调整 `library.rs` 中现行恢复时无条件 `inspect(source)` 的分支：仅缺件且持久材料完整时，从这些材料重新校验和 prepare，不以 ZIP 仍在为前提；材料不存在或损坏则要求验证原包、不能跳过校验或误建实例。
  - IS-1 原生验收：另建空的 QA 数据根（显式独立 library，复用任务 5 seed 和任务 11 的 CF 离线/基础资源可在线边界），保持 `onboarding_complete=false`，从首次设置导入缺件包。记录操作及实例 UUID，退出，令原 ZIP 不在原位置，再正常启动并点「继续导入」。必须直达同一补件页，不出现选包器、不打开下载 Drawer；返回仍在首次设置，再进补件，交付两件正确文件后只有原 UUID 的 catalog 状态变为 Ready，无重复实例或隐式完成设置。负对照：缺的是尚未暂存的原归档时，要求重选并拒绝同名异摘要 ZIP；验证操作与实例身份不变。保存设置状态、导航操作、前后 catalog/任务记录和两种恢复分支截图。
  - Evidence: <attemptDir>/task-11-add-game-native-parity.txt（原生交互另附 PNG/录屏、操作序列和实际数据断言）。
  - Commit: Y — 交付共享导入详情、选择与批量恢复页面；实现和该项回归一起提交。

- [~] 12. 本地化、平台证据与发行文档收口 — blocked by 11
  - Recommended task executor category: deep-low
  - 实施、约束与源码入口：crates/block-ui/locales/{wizard,settings,modpack}.json 及消息属主、runtime/scenarios.rs、docs/{modpack-import,next-tasks,STATUS,test-platforms}.md 和 README。每个用户可见状态做 en/zh-Hans/ja、语义主题/减少动效；演示须正常动效。记录平台、架构、构建 SHA/哈希、360×720 含56px chrome。不会因元数据读取成功把游戏实际可运行标为通过。无修改范围外的账户控件、缓存或检出。
  - Closes: GAP-6。依赖：11。
  - 验收 / QA（未来执行，不是规划实测）：just check；按 docs/test-platforms.md 在已有检出验证 Linux ARM64 和 Windows AMD64 原生显示/键鼠/真实文件拖入，Linux AMD64 验受影响的 OS/核心路径；windows 先设高性能独显。异常路径标 blocked/not_run，不以 build/截图替代交互；用源文件哈希和 catalog 差异证明提交行为。
  - Evidence: <attemptDir>/task-12-add-game-native-parity.txt（原生交互另附 PNG/录屏、操作序列和实际数据断言）。
  - Commit: Y — 本地化、平台证据与发行文档收口；实现和该项回归一起提交。

## Final verification wave
> Runs in parallel after ALL todos. ALL must APPROVE. Surface results and wait for the user's explicit okay before declaring complete.

2026-11-27 本地进度：任务 1、2 已提交，任务 3 已启动。任务 2 的提交字节与独立 launcher 复验清单一致；此前 macOS ARM64 离线 `just check` 通过的快照早于任务 2 的重新提交。任务 7、8 的已验证部分仍留在工作区，原生验收未完成。以下 F1–F4 均保持开放；参见 [任务 2 提交记录](../evidence/add-game-native-parity/task-2-local-commit.md)和[此前交接记录](../evidence/add-game-native-parity/partial-closeout.md)。

- [ ] F1. Plan compliance audit
- [ ] F2. Code quality review
- [ ] F3. Real manual QA
- [ ] F4. Ideal-state fidelity

F1：核对所有 12 项、每个 must-not、证据与提交一一对应。F2：审核密钥范围、错误传播、文件身份、幂等和系统锁；核对 macOS just check。F3：可见界面以真实文件/路径操作，在 Linux ARM64、Windows AMD64 分别保存原速录屏、截图、catalog 差异；CLI 以源/目标摘要及退出状态为证。F4：按下表核对 IS-1…6；伪场景不得充当端到端验收。未通过不得宣称完成。

## Commit strategy
每项验证后可独立撤回；遵循 AGENTS.md、git log -20 及限定路径，提交当项变更与测试；不夹带未跟踪原型/凭据/临时录像。发布与测试机同步按 docs/test-platforms.md 和用户另外授权进行。

## Success criteria
> One row per IS row. The plan is complete only when every IS row has a delivering todo and a proving QA scenario; F4 checks the delivered behavior against these rows 1:1, and a shortfall becomes new `- [ ] N.` rows, never a note.
| IS | Delivering todo(s) | Proving QA scenario | Evidence |
| --- | --- | --- | --- |
| IS-1 | 1, 8, 10, 11 | 在注册边界重验版本继承链；统一任务入口、AppBar、编辑 Drawer 与选择行；统一文件拖放与本地导入页 | 对应 task-1/8/10/11 证据及 F3/F4 清单（含首次设置未完成时，重启后通过「继续导入」恢复原任务） |
| IS-2 | 2, 11 | 定义导入审阅数据与来源身份；交付共享导入详情、选择与批量恢复页面 | 对应 task-2/11 证据及 F3/F4 清单 |
| IS-3 | 3, 4 | 将多版本纯 ZIP 分解为可验证候选；实现批量独立副本、容量预检和幂等恢复 | 对应 task-3/4 证据及 F3/F4 清单 |
| IS-4 | 5, 6 | 精确解析社区项目、文件与官方归属；限定构建凭据和发行门禁 | 对应 task-5/6 证据及 F3/F4 清单 |
| IS-5 | 7, 9 | 对齐版本、加载器目录与最近使用存储；交付新建草稿、独立选择页和 OptiFine | 对应 task-7/9 证据及 F3/F4 清单 |
| IS-6 | 12 | 本地化、平台证据与发行文档收口 | 对应 task-12 证据及 F3/F4 清单 |
