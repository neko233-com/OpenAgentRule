# OpenAgentRule

[English](README.md) | 简体中文

**一套规则系统，服务每个 agent、每位队友、每种领域。**

OpenAgentRule（`oar`）是一个通用的规范驱动开发 CLI。它为任意仓库、agent 或队友维护一套显式、可评审的变更模型——任务或需求增量、有边界的工作流、验收证据、归档。

领域只是配置细节，不是前提。软件、Web、文档、数据，以及游戏、Blender/3D、动画、音频、影视、美术评审、UI/QA 这类多模态工作，用的都是同一套模型；域包（pack）只决定哪种证据算数。

它是本地、对 Git 友好的协作层，不是托管的 agent 编排器。它不调用模型 API，也不替你执行 agent。

## 为何选择 OAR

- **默认通用**：`oar init` 从 `generic` 域包开始。它不假设游戏引擎、语言、框架或托管平台；证据规则不同时再切换域包。
- **单个 Go 二进制**，覆盖 Windows、macOS、Linux——Windows 约 3.8 MB；不需要 npm、Node、Python 或运行时包管理器。HTTPS 复用系统 curl/wget/PowerShell，下载后进行 SHA-256 校验。
- **该快的地方快**：命令的本地工作不等待网络。发布版首次正常使用后会启动分离的后台更新检查（每天最多一次）；已暂存的新版本在下次调用时应用。设置 `OAR_NO_UPDATE=1` 可关闭。
- **域包而非固定引擎列表**：15 个内置域包（`generic`、`software`、`web`、`docs`、`game`、`unity`、`godot`、`ue5`、`blender`、`art`、`animation`、`audio`、`film`、`ui`、`qa`），另支持项目本地 JSON 域包。每个域包声明所需证据类型与指引。
- **分而治之**：用 `stream` 拆分工作，用 `scope` 声明边界，用 `depends_on` 排序；`oar graph` 在 agent 冲突之前就找出重叠的文件归属和依赖环。
- **跨 agent 的团队一致性**：同一段受管区块写入 `AGENTS.md`（Codex 是最高优先级集成，OpenCode 也读这个文件）、`CLAUDE.md`、`CODEBUDDY.md`、`GEMINI.md`、`CONVENTIONS.md`、`.github/copilot-instructions.md`、`.cursor/rules/oar.mdc`、`.trae/rules/oar.md`、`.windsurf/rules/oar.md`、`.codebuddy/rules/oar.md`。标记之外的内容保持原样；`--check` 检测漂移。
- **默认走快路，复杂才上重流程**：`oar start` 只创建任务加一小段能力增量；`--full` 为复杂工作补 proposal/design。`oar done` 一步完成校验、勾完任务、归档。
- **软性需求结构**：需求名就是合并键。允许只写一句需求描述；场景和 MUST/SHALL 能提升评审质量，但不是文书门槛。ADDED/MODIFIED 按名 upsert。
- **多模态证据，携带成本低**：截图、视频、渲染、模型、音频、文档、日志、构建产物会被复制、算校验和并分类——游戏或 3D 仓库能拿到真实的验收凭证，又不会让每条命令变重。
- **并行 agent**：带 TTL 的原子任务租约、包含 stream/依赖/scope 边界的上下文、complete/release/next 命令，以及 team/loop 工作流模板。
- **与语言无关的路径**：队友可以各自使用英文、简体/繁体中文、日文或韩文目录名，同时共享稳定的逻辑键。

## 自举

本仓库自己在用 OAR。[`agent-rule/project.json`](agent-rule/project.json) 指向仓库内的 specs、changes 与 archive；基线能力规范位于 `agent-rule/specs/`；每次发布的变更都归档在 `agent-rule/archive/` 下。

CI 从当前 checkout 构建 OAR 二进制，并跑与用户文档中相同的检查：

```bash
oar sync --check
oar validate --all
oar graph --strict
oar doctor
```

这样，发布出去的工作流会持续被发布它的项目本身检验。

## 安装

### Windows PowerShell

```powershell
# 下载当前 main 分支的脚本，先审阅，再执行：
Invoke-WebRequest -UseBasicParsing `
  https://raw.githubusercontent.com/neko233-com/OpenAgentRule/main/scripts/install.ps1 `
  -OutFile .\install-oar.ps1
notepad .\install-oar.ps1
.\install-oar.ps1 -Version v0.4.0
oar --version
```

默认目录是 `%LOCALAPPDATA%\Programs\oar`。脚本不会修改执行策略或用户 PATH；需要时按打印出的 PATH 提示自行处理。如果脚本执行被拦截，使用下面的手动解压方式。如果安全策略允许一次性放行，可以只对这份已审阅的文件执行 `powershell -NoProfile -ExecutionPolicy Bypass -File .\install-oar.ps1`；**不要**修改机器级执行策略。

### Linux / macOS

```bash
# 下载当前 main 分支的脚本，先审阅，再执行：
curl -fL https://raw.githubusercontent.com/neko233-com/OpenAgentRule/main/scripts/install.sh -o install-oar.sh
less install-oar.sh
sh install-oar.sh
oar --version
```

默认目录是 `~/.local/bin`，可用 `OAR_INSTALL_DIR` 修改。

安装脚本会下载 release 归档与 `checksums.txt`，在复制二进制**之前**校验 SHA-256，不匹配就拒绝安装。它们不修改 shell 配置文件。脚本会自动选择 Windows amd64/arm64、Linux amd64/arm64、macOS amd64/arm64。默认安装当前稳定版 `v0.4.0`。

### Go

```bash
go install github.com/neko233-com/OpenAgentRule/cmd/oar@latest
```

上面的命令安装最新打了 tag 的版本。想跟随下一个 tag 之前的未发布改动，用 `@main`：

```bash
go install github.com/neko233-com/OpenAgentRule/cmd/oar@main
```

在 `proxy.golang.org` 慢或不可用的网络环境，可使用面向中国开发者的公共 Go module 代理：

```bash
# 仅当前 shell
GOPROXY=https://goproxy.cn,direct go install github.com/neko233-com/OpenAgentRule/cmd/oar@latest

# 或对当前用户的 Go 工具链持久生效
go env -w GOPROXY=https://goproxy.cn,direct
```

```powershell
$env:GOPROXY = 'https://goproxy.cn,direct'
go install github.com/neko233-com/OpenAgentRule/cmd/oar@latest
```

`goproxy.cn` 代理 Go module 与校验和数据库；它**不会**让 GitHub Release 归档下载变快。公共 module 请保持 Go 校验和数据库开启。私有 module 请按组织策略配置 `GOPRIVATE`/`GONOSUMDB`，不要全局关闭校验。

### 手动下载与校验和验证

如果无法下载或执行安装脚本，从 [GitHub Releases](https://github.com/neko233-com/OpenAgentRule/releases) 下载对应归档并手动解压。把 `v0.4.0` 换成你要安装的版本，并核对资产名。

```powershell
# Windows amd64 示例；在下载文件所在目录执行。
$version = 'v0.4.0'
$asset = "oar_${version}_windows_amd64.zip"
$line = Get-Content .\checksums.txt | Where-Object {
  $parts = $_.Trim() -split '\s+', 2
  $parts.Count -eq 2 -and $parts[1].Trim().TrimStart('*') -eq $asset
} | Select-Object -First 1
if (-not $line) { throw "Missing checksum entry for $asset" }
$expected = ($line.Trim() -split '\s+')[0].ToLowerInvariant()
$actual = (Get-FileHash .\$asset -Algorithm SHA256).Hash.ToLowerInvariant()
if ($actual -ne $expected) { throw "SHA-256 mismatch: $actual" }
Expand-Archive .\$asset -DestinationPath .\oar-unpacked
```

```bash
# Linux amd64 示例；按你的系统/架构选择对应资产。
grep '  oar_v0.4.0_linux_amd64.tar.gz$' checksums.txt | sha256sum -c -
tar -xzf oar_v0.4.0_linux_amd64.tar.gz
```

Release 工作流会发布 Windows/Linux/macOS 的 amd64 与 arm64 归档，以及 `checksums.txt`。

如果 GitHub release 下载不可用，可以使用 HTTPS 反向代理前缀。**代理可以看到甚至篡改下载的字节；用同一个代理校验 SHA-256 不构成独立的信任锚。** 要更强保证，请通过另一条可信渠道获取 `checksums.txt`，或按组织的软件供应链流程校验签名 tag/release。

```bash
# 仅示例：公共前缀是第三方服务，不是 OAR 的镜像，也不构成保证。
# gh-proxy.com 在 2026-12-07 的一次探测中返回过 checksums.txt；可用性会变化。
# 使用前请确认当前服务状态与组织策略。
OAR_GITHUB_PREFIX='https://gh-proxy.com/' OAR_VERSION=v0.4.0 sh install-oar.sh
```

```powershell
$env:OAR_GITHUB_PREFIX = 'https://gh-proxy.com/'
.\install-oar.ps1 -Version v0.4.0
```

如果某个前缀失败，就重试官方地址或另一个独立管理的来源；不要盲目不断换代理。企业团队可以把六个归档与 `checksums.txt` 放到内部托管：

```bash
OAR_RELEASE_BASE_URL='https://artifacts.example.com/oar/v0.4.0' sh install-oar.sh
```

```powershell
.\install-oar.ps1 -Version v0.4.0 -ReleaseBaseUrl 'https://artifacts.example.com/oar/v0.4.0'
```

### 离线 / 内网安装

1. 在一台联网机器上下载对应归档与 `checksums.txt`。
2. 校验 SHA-256；如组织要求，再扫描二进制并验证来源。
3. 把归档与可信的 `checksums.txt` 复制到目标机器。
4. 用本地归档与校验和文件运行安装脚本，或手动解压并把 `oar`/`oar.exe` 放到 PATH。

```bash
OAR_ARCHIVE_FILE=/path/to/oar_v0.4.0_linux_amd64.tar.gz \
OAR_CHECKSUMS_FILE=/path/to/trusted/checksums.txt \
sh install-oar.sh
```

```powershell
.\install-oar.ps1 -Version v0.4.0 `
  -ArchiveFile C:\path\to\oar_v0.4.0_windows_amd64.zip `
  -ChecksumsFile C:\path\to\trusted\checksums.txt
```

`OAR_CHECKSUMS_FILE` 只是提供预期哈希；它不会让一份不可信的校验和文件变得可信。既没有 Go 也没有预编译二进制时，替代方案是把源码引入受控构建环境，用 `CGO_ENABLED=0 go build ./cmd/oar` 自行构建。

### 缺少 `oar`：优先使用项目内引导器（推荐）

本版本初始化的项目会在 `agent-rule/bin/` 下生成三个可提交的小脚本：

```text
agent-rule/bin/oar                 # Linux/macOS POSIX 入口
agent-rule/bin/oar.cmd             # Windows 入口
agent-rule/bin/oar-bootstrap.ps1   # Windows 下载/校验/执行辅助脚本
```

即使电脑没有全局 `oar`，Agent 也可直接在项目根目录运行：

```powershell
# Windows
.\agent-rule\bin\oar.cmd status
```

```bash
# Linux/macOS
./agent-rule/bin/oar status
```

引导器依次查找 `OAR_BIN`、用户级版本缓存和已有全局安装；都没有时，会选择 GitHub 直连/代理路线，下载对应平台裸二进制，使用系统内置哈希能力校验 `checksums.txt` 后执行。下载提示写入 stderr，不会污染 `--json` 输出。只提交脚本，不要提交下载的二进制。`oar sync` 会更新引导器，`oar sync --check` 会检测漂移。

受限网络可将 `OAR_LAUNCH_BASE` 指向可信的本地/内网 release 目录（其中包含 `oar_<version>_<os>_<arch>[.exe]` 与 `checksums.txt`），或用 `OAR_BIN` 指定已有可执行文件。引导器内嵌版本随每次发布更新。

如果不使用项目内引导器，也可以执行全局安装。安装脚本默认解析最新 release，自动选择 Windows/Linux/macOS × amd64/arm64，校验 SHA-256，并安装到稳定的用户级全局目录：

```powershell
# Windows：%LOCALAPPDATA%\Programs\oar，并尽可能加入用户 PATH。
powershell -NoProfile -ExecutionPolicy Bypass -Command "iwr -useb https://raw.githubusercontent.com/neko233-com/OpenAgentRule/main/scripts/install.ps1 | iex"
```

```bash
# Linux/macOS：~/.local/bin，并尽可能写入当前 shell 配置。
curl -fsSL https://raw.githubusercontent.com/neko233-com/OpenAgentRule/main/scripts/install.sh | sh
```

Agent 也可以执行 `oar bootstrap` 输出这些命令。`OAR_INSTALL_DIR` 可修改安装位置；`OAR_NO_PATH_UPDATE=1` 可禁止修改 PATH 或 shell 配置。

### 版本与自动更新

```bash
oar --version          # 当前版本
oar upgrade --check    # 显式检查；--json 便于 agent 判断
oar upgrade            # 立即下载、校验并替换
oar upgrade --force    # 强制重装最新 release
```

发布版首次正常调用后会在后台检查一次，此后最多每 24 小时一次。它会并发探测 GitHub 直连与配置的代理路线，缓存最快可用路线，下载当前平台的裸二进制并校验 `checksums.txt` 后暂存；下次调用再次校验暂存摘要并安全替换。失败不会阻塞当前命令，旧版本继续工作。

- **开关**：`OAR_NO_UPDATE=1` 或 `OAR_UPDATE_POLICY=off` 关闭后台检查；`CI` 与本地 `dev` 构建也会跳过。`OAR_UPDATE_MIRRORS` 是逗号分隔的路线前缀列表，`off` 表示只走 GitHub 直连。
- **状态**：路线缓存、检查时间与待安装文件位于系统用户缓存目录的 `oar/` 下；更新不会修改项目文件。
- **信任边界**：代理只解决可达性。若代理同时提供二进制与 `checksums.txt`，SHA-256 并不构成独立身份认证；高安全环境应通过可信渠道获取校验和，或验证签名 release。

每次 release 的 `checksums.txt` 同时覆盖归档与裸二进制，仍可手动或由 agent 替换。

## 快速开始

```bash
cd your-project
oar init --lang en --profile generic
oar domain list

# 小改动走快路：任务 + 一段规范增量。
oar start readme-tweak --capability docs --scope "README.md"

# 跨模块/高风险工作：补 stream、依赖和完整文档。
oar propose core-spec --capability combat --stream combat --scope "src/core/**" --full
oar propose hit-feedback --capability combat --stream combat \
  --depends-on core-spec --scope "src/combat/feedback/**" --visual --full
oar graph                       # 查看 stream、阻塞项、scope 冲突

# 编辑 tasks.md 与 specs/<capability>/spec.md。proposal/design 可选。
oar validate hit-feedback
oar status hit-feedback --json

# 附上域包要求的、真正检查过的证据。
oar evidence add hit-feedback --type screenshot --path ./capture.png --description "Hit feedback at 60 FPS"
oar evidence add hit-feedback --type log --path ./playtest.log --description "Playtest log: no console errors"

oar graph --strict              # CI：scope 冲突或依赖问题即失败
oar done hit-feedback --agent your-name   # 校验 + 检查剩余任务 + 归档
oar history
oar recover                     # 仅在归档/历史写入被中断后使用
oar doctor                      # 诊断漂移、依赖与恢复状态
```

`start` 与 `propose` 只创建模板，不会把它变成已批准的需求。`done` 是真实验证之后的快捷方式，不是"测试跑过了"的证明。它会先校验，并仍然强制依赖、证据、合并与归档安全。代码评审需要检查点时，分开使用 `oar validate`、`oar complete`、`oar archive`。

### 核心概念

| 概念 | 含义 |
| --- | --- |
| **变更包** | `agent-rule/<changes>/<id>/`，含任务、`change.json`、证据、租约、能力增量，以及可选的 proposal/design 文档。 |
| **需求增量** | `specs/<capability>/spec.md` 中的具名需求；归档时 ADDED/MODIFIED 按名 upsert，REMOVED 按名删除。 |
| **域包** | 声明式的画像，定义指引与所需证据类型。内置或项目本地 JSON。 |
| **Stream** | 工作流标签，用于把相关变更分组以便协调与汇报。 |
| **Scope** | 变更拥有的相对路径/glob。`oar graph` 标出相互独立变更之间的重叠。 |
| **依赖** | 必须先归档、当前变更才能归档的另一个变更。 |
| **证据** | 复制进变更目录并记录 SHA-256 的文件，分类为主证据或验证证据。 |
| **租约** | 面向并行 agent 的限时任务所有权。租约只做协调，不证明正确性。 |

## Ship：一条命令从变更到发布

`oar ship <change-id>` 执行 `project.json` 中声明的链路。OAR 从不猜构建系统：命令由你指定，因此同一条命令既能用于 Unity player 构建、Go CLI，也能用于文档部署。

```json
{
  "ship": {
    "steps": [
      {"name": "build", "run": "go build -trimpath -o dist/oar.exe ./cmd/oar"},
      {"name": "test", "run": "go test ./... -count=1"},
      {"name": "publish", "run": "gh release create v0.4.0 dist/* --generate-notes"}
    ]
  }
}
```

- 遇到第一个失败步骤即停止，报出步骤名并返回其退出码。
- 每一步的输出都作为 `log` 证据附到变更上，失败也包含在内。
- `--from <step>` 续跑，`--dry-run` 打印解析后的命令，`--json` 按步骤报告。
- `--fast` 成功即归档，因此热修成本就是 `oar start` 加 `oar ship --fast`。
- `"evidence": false` 可关闭日志采集。

## 域包

域包声明某类工作如何被验证。`init --profile` 接受任意内置或项目本地域包；单个变更可用 `propose --profile` 覆盖。

| 域包 | 类别 | 主证据 | 验证证据 | 强制要求 |
| --- | --- | --- | --- | --- |
| `generic` | software | screenshot, video | log, build | 否 |
| `software` | software | screenshot, video | log, build | 否 |
| `web` | software | screenshot, video | log, build | 否 |
| `docs` | docs | document, screenshot | log | 否 |
| `game` | game | screenshot, video | log, build | 否 |
| `unity` / `godot` / `ue5` | game | screenshot, video | log, build | 否 |
| `blender` | dcc | render, screenshot, video | log, build | **是** |
| `art` | art | screenshot, render, video | log, document | **是** |
| `animation` | art | video, render | log | **是** |
| `audio` | media | audio | log | **是** |
| `film` | media | video, render | log | **是** |
| `ui` | software | screenshot, video | log, build | **是** |
| `qa` | software | document, screenshot | log | **是** |

"强制要求"意味着即使不传 `--visual` 也会强制证据——适合 Blender、美术、动画、音频、影视、UI 与 QA 工作。

### 自定义域包

创建 `agent-rule/domains/<name>.json`，再激活：

```json
{
  "name": "tabletop",
  "label": "Tabletop / board game",
  "category": "game",
  "description": "Rules, cards, and print-and-play assets.",
  "evidence": {
    "primary": ["document", "screenshot"],
    "verify": ["log"],
    "always": true
  },
  "guidance": "Record print size, component list, and rulebook version.",
  "design_hints": ["Component list", "Print resolution", "Playtest matrix"]
}
```

```bash
oar domain add ./tabletop.json     # 校验并复制到 agent-rule/domains/
oar domain list
oar domain show tabletop
oar domain use tabletop            # 更新 project.json（不动 project.md）
```

支持的证据类型有 `screenshot`、`video`、`log`、`build`、`render`、`model`、`audio`、`document`。类别有 `software`、`game`、`dcc`、`art`、`media`、`docs`、`custom`。

## 分而治之

OAR 显式建模并行，而不是指望 agent 不撞车：

1. **按 stream 与能力切分** —— 一个变更对应一个可独立验证的结果。
2. **声明文件归属** —— `--scope` 接受逗号分隔的相对路径或 glob。
3. **用依赖排序合并** —— `--depends-on a,b`；依赖仍活跃时 `archive` 会拒绝。
4. **并行之前先看图** —— `oar graph` 展示 stream、任务进度、`blocked-by`、环和重叠 scope。
5. **用租约协调执行** —— `oar claim` / `oar complete` 让 agent 不碰彼此的任务。

```bash
oar propose ui-shell --capability ui --stream ui --scope "src/ui/**"
oar propose ui-theme --capability ui --stream ui \
  --depends-on ui-shell --scope "src/ui/theme/**"
oar graph --strict
```

scope 冲突检测是保守的前缀/glob 启发式：`src/ui/**` 与 `src/ui/theme/**` 冲突，完全相同的模式也冲突。它是规划辅助，不是文件系统沙箱。`archive` 强制依赖顺序；`validate` 拒绝未知依赖、自依赖和环。

### CI 配方

提交 `agent-rule/project.json`、`project.md`、specs、活跃/已归档变更、history（如需）以及生成的入口文件。不要提交 `.oar-lock/` 目录。然后运行：

```bash
oar sync --check
oar validate --all
oar graph --strict
oar doctor
```

在仓库根目录或子目录运行都可以；OAR 会向上查找发现项目。归档合并应与实现放在同一个 Git 变更里评审。

`oar init` 在省略 `--lang` 时会检测系统语言，支持 `en`、`zh-CN`、`zh-TW`、`ja`、`ko`。`OAR_LANG` 可覆盖检测结果。

默认逻辑目录映射：

| 语言 | `specs` | `changes` | `archive` |
| --- | --- | --- | --- |
| en | `specs` | `changes` | `archive` |
| zh-CN | `规范` | `变更` | `归档` |
| zh-TW | `規範` | `變更` | `封存` |
| ja | `仕様` | `変更` | `アーカイブ` |
| ko | `사양` | `변경` | `보관` |

不要单独重命名这些目录。agent 应通过 `project.json` 解析它们。

## 并行 agent 协议

```bash
oar graph --strict
oar workflow add-combat --type team,loop
oar claim add-combat 1.1 --agent alpha --ttl 30m
oar context add-combat --agent alpha --task 1.1   # 含 stream/依赖/scope

# 只在分配到的 scope 内工作，并验证结果。
oar complete add-combat 1.1 --agent alpha
oar next add-combat --agent alpha   # 返回任务 ID，但不认领
oar claim add-combat 2.1 --agent alpha --ttl 30m
oar release add-combat 2.1 --agent alpha
```

租约防止同一任务被两个活跃认领。过期租约可以被接管。任务复选框仍是完成记录；`complete` 更新被分配的那个复选框。租约状态是本地协调数据，因此让多个 agent 对着同一个工作树运行，或通过常规 Git 流程同步相关文件。

多份 clone/worktree 时，把规范变更像其他项目文件一样提交与合并。不要假设一个 clone 里的租约在另一个 clone 可见。

## 证据与多模态工作流

证据按类型分类，而不是按产品：

| 类型 | 典型用途 |
| --- | --- |
| `screenshot` | UI 状态、视口、美术评审、QA 证据 |
| `video` | 玩法、动画、交互流程、过场 |
| `render` | Blender/3D 最终或预览渲染、帧序列 |
| `model` | 待评审的 `.blend`/`.fbx`/`.gltf` 导出或资产包 |
| `audio` | 音效、音乐、配音、混音参考 |
| `document` | 美术需求、QA 报告、测试计划、印刷规格 |
| `log` | 控制台输出、渲染日志、试玩/QA 执行日志 |
| `build` | 引擎构建、打包、导出或 CI 产物摘要 |

示例：

```bash
# Blender：始终要求 render/screenshot/video 之一，外加 log/build。
oar propose sculpt-helmet --profile blender --capability assets \
  --stream characters --scope "assets/characters/helmet/**"
oar evidence add sculpt-helmet --type render --path ./helmet.png --description "Final render, 128 samples"
oar evidence add sculpt-helmet --type log --path ./render.log --description "Blender 4.x Cycles render log"

# 美术评审：始终要求视觉证据，外加评审记录或 QA 日志。
oar propose ui-pass --profile art --capability ui-art --scope "art/ui/**"
oar evidence add ui-pass --type screenshot --path ./menu.png --description "Reviewed 1440p menu"
oar evidence add ui-pass --type document --path ./review.md --description "Art review notes and revisions"

# 音频：始终要求音频文件，外加导入/混音日志。
oar propose sword-sfx --profile audio --capability audio --scope "audio/sfx/**"
oar evidence add sword-sfx --type audio --path ./sword.wav --description "Final SFX, -14 LUFS"
oar evidence add sword-sfx --type log --path ./import.log --description "Engine import and mix log"
```

`validate` 会检查证据文件存在、SHA-256 匹配，并强制域包的主/验证证据列表。`context` 要求 agent 真正查看对应媒介；如果 agent 无法查看图片/视频/音频/渲染结果，它必须说明这一限制并请求人工或多模态验证，而不是声称成功。

哈希能发现意外修改或文件缺失，但它不证明截图真实、渲染是最终版，也不证明测试通过。请评审证据，并用 CI 做可复现验证。

## Agent 一致性

`oar sync` 把同一段受管区块写入所有受支持的入口文件：

| Agent | 文件 |
| --- | --- |
| **Codex（最高优先级）** | `AGENTS.md` |
| OpenCode | `AGENTS.md`（也读 `CLAUDE.md` 作为兜底） |
| Claude Code | `CLAUDE.md` |
| WorkBuddy / CodeBuddy | `CODEBUDDY.md` 与 `.codebuddy/rules/oar.md` |
| Gemini CLI | `GEMINI.md` |
| Aider | `CONVENTIONS.md` |
| GitHub Copilot | `.github/copilot-instructions.md` |
| Cursor | `.cursor/rules/oar.mdc`（`alwaysApply: true`） |
| Trae | `.trae/rules/oar.md` |
| Windsurf | `.windsurf/rules/oar.md`（`trigger: always_on`） |

```bash
oar sync --check   # CI / 交付前漂移检查
oar sync           # 修复受管区块
oar doctor         # 合并诊断漂移 + 依赖 + 恢复状态
```

只有 `<!-- OAR:BEGIN ... -->` 与 `<!-- OAR:END -->` 之间的内容会被替换，标记之外属于你自己的说明保持原样。`project.md` 由团队撰写，`sync` 永不覆盖。入口文件是生成的指引，不能保证各厂商工具一定加载它；请确认你所用 agent 的发现规则与版本。

在 CI 中，测试之后加上：

```bash
oar sync --check
```

## 命令参考

运行 `oar help` 查看完整的本地命令列表。

| 命令 | 用途 |
| --- | --- |
| `init [--global] [--profile <domain>]` | 创建项目/全局配置与目录 |
| `domain list/show/add/use` | 查看内置/自定义域包并切换项目域 |
| `start <id> --capability <name>` | 轻量变更：任务 + 规范增量；接受与 `propose` 相同的协调参数 |
| `propose <id> --capability <name> [--full]` | 创建变更；`--full` 补 proposal/design；支持 `--profile`、`--visual`、`--stream`、`--depends-on`、`--scope` |
| `status [id] [--json]` | 列出变更或任务进度；JSON 含域、stream、依赖与 scope |
| `graph [--json] [--strict]` | 展示工作流、blocked-by 依赖、环与 scope 冲突 |
| `show <id>` | 展示 proposal/design（如存在）与任务 |
| `validate <id>` / `validate --all` | 校验单个或全部活跃变更、依赖、需求结构、任务与证据 |
| `done <id>` | 一步完成校验、勾完剩余任务并归档 |
| `archive <id>` | 合并增量、归档变更、追加历史；依赖活跃时拒绝 |
| `history [--limit N]` | 重放待处理事件并显示最近历史 |
| `recover` | 完成/回滚被中断的归档并重放待处理历史 |
| `evidence add/list` | 复制、计算校验和、列出证据 |
| `claim/release/complete/next` | 协调任务所有权 |
| `context <id>` | 构建含全局/项目规则、边界与证据策略的限定上下文 |
| `workflow <id> --type team,loop` | 添加协作协议 |
| `sync [--check]` | 更新或校验每个 agent 入口区块 |
| `doctor [--json] [--strict]` | 诊断漂移、依赖问题、待处理历史与被中断的归档 |
| `upgrade` | 打印带外更新路径（不联网、不自我替换） |
| `ship <id> [--fast] [--from <step>] [--dry-run] [--json]` | 执行项目的 `ship.steps` 链路并记录证据 |

## 仓库结构

```text
cmd/oar/                 CLI 入口
internal/cli/            参数解析与命令输出
internal/config/         语言、路径与项目配置
internal/domain/         内置与项目本地域包
internal/spec/           需求增量解析与合并
internal/change/         任务、证据、租约、图、归档、历史
internal/sync/           受管 agent 入口区块
internal/templates/      变更与工作流模板
website/                 静态双语官网与文档
```

## 开发

```bash
CGO_ENABLED=0 go test ./... -count=1
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build ./cmd/oar
```

支持 Go 1.22+；作者验证环境为 Go 1.27.4 加 `CGO_ENABLED=0`。

官网无需 npm install 或构建步骤，用任意静态 HTTP 服务器托管 `website/` 即可。

## 范围与限制

- 需求解析使用精确的 `## ADDED Requirements`、`## MODIFIED Requirements`、`## REMOVED Requirements` 段落，以及 `### Requirement:` 与 `#### Scenario:` 条目。重复段落、重复名称和未知的非空段落都会被拒绝。
- 归档会把具名需求合并进 `agent-rule/<specs>/<capability>/spec.md`，同时保留后续 H2 段落。项目级锁串行化归档，基线写入使用原子替换。恢复日志保存原始基线字节与合并后的哈希。目录重命名之前的普通失败会恢复所有能力；崩溃之后，`oar recover` 只回滚未被改动过的合并基线，或补完已经移动的归档。如果崩溃后基线被手工编辑，恢复会停止而不是覆盖它。这是针对本地目录的崩溃恢复，不是多目录文件系统事务，也不保证掉电持久性；团队恢复仍走 Git 提交/同步。
- 租约与证据写入对共享同一个 `agent-rule` 目录的 agent 使用锁；它们不是分布式共识、沙箱或 agent 进程监管。写入失败的历史保留在 `history-pending.jsonl`，由 `oar history` 重放。归档历史事件带稳定 ID 以防重复重放。末尾不完整的 JSON 行会在新追加之前保存到 `.incomplete-*` 隔离文件；结构完整但语义无效的 JSON 仍需人工检查。
- 域包与证据策略是声明式的。`oar` 强制文件存在、必需类型和 SHA-256，但无法判断渲染好不好、是否遵循美术方向、试玩是否具代表性。
- scope 冲突检测是基于声明元数据的保守前缀/glob 启发式。它不解析构建图，也不锁文件系统。把它当规划闸门，不是沙箱。
- `depends_on` 只排序归档/合并，不阻止 agent 开始探索性工作；`oar graph` 暴露活跃阻塞项，`archive` 强制执行它们。
- agent 入口文件遵循各厂商在本版本发布时文档化的发现机制。厂商可能改变优先级或文件名；`oar doctor` 只检查 OAR 管理的漂移，不检查厂商行为。
- CLI 不提供账号、云同步、遥测或模型网关。

## 许可证

MIT。见 [LICENSE](LICENSE)。
