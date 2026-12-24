<div align="center">
  <img src="doc/logo.svg" alt="pet-yazi logo" width="160" />
  <h1>pet-yazi</h1>
  <p>基于 <a href="https://github.com/knqyf263/pet">knqyf263/pet</a> 改造的独立 <strong>Yazi 风格双栏 TUI</strong> 命令行片段管理器</p>

  <p>
    <img src="https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.21+" />
    <img src="https://img.shields.io/badge/TUI-Bubble%20Tea-f5c2e7?style=flat-square&labelColor=313244" alt="Bubble Tea" />
    <img src="https://img.shields.io/badge/Theme-Yazi%20Sync-89b4fa?style=flat-square&labelColor=313244" alt="Yazi Theme Sync" />
    <img src="https://img.shields.io/badge/License-MIT-a6e3a1?style=flat-square&labelColor=313244" alt="MIT License" />
    <img src="https://img.shields.io/badge/Vibe%20Coding-Neon-ff87ff?style=flat-square&labelColor=313244" alt="Vibe Coding with Neon" />
  </p>
</div>

> **Vibe Coding 说明**：本项目基于 [knqyf263/pet](https://github.com/knqyf263/pet) 通过 **Vibe Coding** 方式开发完成，核心代码、交互设计与 SVG 图标均由 **Neon** 模型协作生成。

## 核心特性

### 1. 极简无边框双栏 TUI + 动态同步 Yazi 配色
- **启动自动跟随 Yazi 主题**：自动读取 `$YAZI_CONFIG_HOME/theme.toml` 或 `~/.config/yazi/theme.toml` 的配色与圆角胶囊样式（未安装 Yazi 时自动回退到内置 Catppuccin Mocha 主题）。
- **左栏（分类与标签）**：内置 `All`、`Recent`、`Project` 视图与自动聚合的标签列表，极简无外框，仅用细竖线分隔。
- **右主栏（双行卡片列表）**：第 1 行展示「描述 + 右对齐标签」，第 2 行展示带 `$ ` 前缀的单行命令预览（高亮 `<param>` 占位符与当前搜索词），支持 <kbd>Space</kbd>/<kbd>v</kbd> 批量多选与项目级 `*` 标识。
- **底部自适应详情抽屉**：短命令不占额外空间；遇到超长命令、多行命令、自定义 `workdir`/`shell` 或 `output` 时自动在底部展开完整详情，也可随时按 <kbd>Ctrl</kbd>+<kbd>P</kbd> 手动开关并用 <kbd>J</kbd>/<kbd>K</kbd> 滚屏。
- **底部状态栏**：Yazi 风格圆角模式胶囊（`NOR` / `FLT` / `SEL N` / `FND` / `PRM` / `DEL` / `STS` / `HLP` / `ERR`）、来源文件提示、排序模式与游标位置。
- **内置统计仪表盘**：在 TUI 内按 <kbd>g</kbd> → <kbd>i</kbd>（或 <kbd>F2</kbd>），或在终端执行 `pet stats`（支持 `--top`、`--unused`、`--json`/`--yaml`），可视化查看总览指标、Top 常用命令条形图、Tag 分布、重复/吃灰片段体检，并可在 TUI 中按 <kbd>Enter</kbd> 直接跳转到目标片段或标签。

### 2. 打开即搜 + 一步上屏/执行 + 统一检索引擎
- **直入 Filter 模式**：输入 `p` 打开后自动处于 `FLT` 过滤态，直接打字即可筛选；更支持 `p <query>` 命令行直通预过滤（如 `p docker ps`、`p #pio run`）。
- **过滤态一步操作**：在 `FLT` 模式下无需退出即可按 <kbd>Enter</kbd> 直接上屏、<kbd>Ctrl</kbd>+<kbd>X</kbd> 直接执行、<kbd>Ctrl</kbd>+<kbd>Y</kbd> 直接复制、<kbd>Ctrl</kbd>+<kbd>J</kbd>/<kbd>K</kbd> 上下选行。
- **两段式 `Esc`**：在 `FLT` 中首次按 <kbd>Esc</kbd> 退回 `NOR` 且**保留筛选结果**，方便继续用 `l` 编辑、`d` 删除、`Space` 多选；再次按 <kbd>Esc</kbd> 清空筛选，第三次退出。
- **描述 + 标签 + 命令全字段检索**：支持 `#tag` 精确标签词（如 `#pio compiledb`）、中英文子序列模糊匹配、相关度 + Frecency 综合排序，以及命中的关键词高亮。
- **原生外部 Vim 编辑**：按 <kbd>l</kbd> 用 `$EDITOR`/`vim` 编辑当前单条 `[[snippets]]` TOML，按 <kbd>a</kbd> 打开预填模板新建片段，按 <kbd>e</kbd> 编辑整份来源 TOML；保存后严格校验 TOML 并原子写回、无缝回到 TUI。

### 3. 一键收藏上一条命令 + `p` 壳层无缝集成

```mermaid
flowchart LR
    A["终端输入 p 或 p &lt;query&gt;"] --> B["pet-yazi 双栏 TUI (直入 FLT)"]
    B -- "Enter" --> C["写入 INSERT 标记"]
    B -- "Ctrl+X / x" --> D["写入 EXEC 标记"]
    C --> E["Zsh print -z / Fish commandline -r<br/>命令上屏到提示符，可编辑后再回车"]
    D --> F["写入 Shell 历史并 eval 执行<br/>cd / export 在父 Shell 直接生效"]
    G["终端输入 p save"] --> H["捕获上一条 Shell 命令<br/>在 Vim 中预填模板并校验保存"]
```

### 4. CLI、安全与参数模板引擎增强
- **快捷收藏**：新增 `pet save [command...]` 与壳层集成 `p save`（自动捕获刚跑过的上一条命令并唤起 `$EDITOR`/`vim`）。
- **CRUD 与结构化输出**：内置 `pet delete`（别名 `rm`）、`pet prev`（重跑上次命令）、`pet new` 非交互参数（`-d` / `--tags` / `--shell` / `--workdir` + 管道 stdin），以及 `list` / `search` 的 `--json` / `--yaml` 输出。
- **参数引擎升级**：支持转义 `\<...\>`、可选参数 `<param?=default>`、异步动态命令候选 `<param=$(cmd)>` 与环境变量默认值。
- **项目级安全信任机制**：自动发现项目 `.pet.toml`，首次使用其动态参数或自定义 `shell` 需经 SHA-256 校验授权（TUI 按 <kbd>t</kbd> 或执行 `pet trust`）。

## TUI 键位速查

| 按键 | 模式 | 功能说明 |
| --- | --- | --- |
| 直接输入 | `FLT` | 启动即处于过滤态，支持匹配描述、标签、命令及 `#tag` 前缀词 |
| <kbd>Enter</kbd> | `FLT` / `NOR` | 上屏不执行（放入命令行缓冲区，有 `<param>` 时先填参数） |
| <kbd>Ctrl</kbd>+<kbd>X</kbd> / <kbd>x</kbd> | `FLT` / `NOR` | 立即在当前父 Shell 中执行并记入历史 |
| <kbd>Ctrl</kbd>+<kbd>Y</kbd> / <kbd>y</kbd> | `FLT` / `NOR` | 复制展开后的命令到剪贴板 |
| <kbd>Ctrl</kbd>+<kbd>J</kbd> / <kbd>K</kbd> | `FLT` | 过滤态下直接上下移动选中行（也支持 `↑`/`↓`） |
| <kbd>Esc</kbd> | `FLT` → `NOR` | 两段式：第 1 次退回 `NOR` 保留筛选，第 2 次清筛选，第 3 次退出 |
| <kbd>h</kbd> / <kbd>l</kbd> | `NOR` | 左栏 ⇄ 主栏；主栏按 <kbd>l</kbd> 用 `$EDITOR`/`vim` 编辑当前单条 TOML |
| <kbd>j</kbd> / <kbd>k</kbd> | `NOR` | 上下移动（支持首尾循环）；<kbd>J</kbd>/<kbd>K</kbd> 滚动底部详情抽屉 |
| <kbd>Ctrl</kbd>+<kbd>P</kbd> | `NOR` | 手动开关底部详情抽屉 |
| <kbd>f</kbd> / <kbd>/</kbd> / <kbd>?</kbd> | `NOR` | 重新进入过滤（`FLT`）或原地高亮查找跳转（`FND`，配合 `n`/`N`） |
| <kbd>Space</kbd> / <kbd>v</kbd> | `NOR` | 多选片段以批量上屏、执行、复制或删除 |
| <kbd>a</kbd> / <kbd>e</kbd> / <kbd>d</kbd> | `NOR` | Vim 模板新建 / 整文件编辑 / 删除（含二次确认） |
| <kbd>g</kbd> / <kbd>s</kbd> | `NOR` | Goto 菜单（`gg`/`ga`/`gp`/`gr`/`gt`/`gi`/`g?`）与 Sort 菜单（`sf`/`sd`/`sc`/`sr`） |
| <kbd>g</kbd><kbd>i</kbd> / <kbd>F2</kbd> | 全局 | 打开内置统计仪表盘（`Overview` / `Top Used` / `Tags` / `Unused`，支持 `Enter` 直跳） |
| <kbd>t</kbd> / <kbd>p</kbd> | `NOR` | 信任当前 `.pet.toml` / 重跑上次执行的命令 |
| <kbd>F1</kbd> / <kbd>Ctrl</kbd>+<kbd>/</kbd> | 全局 | 打开内置快捷键帮助浮层（也可按 `g` → `?`） |

## 编译与安装

<p>
  <img src="https://img.shields.io/badge/Zsh-print%20--z-89dceb?style=flat-square&logo=zsh&logoColor=1e1e2e&labelColor=313244" alt="Zsh" />
  <img src="https://img.shields.io/badge/Bash-Readline-a6e3a1?style=flat-square&logo=gnubash&logoColor=white&labelColor=313244" alt="Bash" />
  <img src="https://img.shields.io/badge/Fish-commandline-fab387?style=flat-square&labelColor=313244" alt="Fish" />
  <img src="https://img.shields.io/badge/PowerShell-pwsh-89b4fa?style=flat-square&labelColor=313244" alt="PowerShell" />
</p>

需要 Go 1.21+。

### 方式一：与原版 `pet` 共存（推荐）

保留原有 `pet` 作为保底，将新版编译到 `~/.local/bin/pet-yazi`（两者默认共享 `~/.config/pet/snippet.toml`）：

```zsh
mkdir -p ~/.local/bin
go build -o ~/.local/bin/pet-yazi .
```

直接用内置命令生成与 `~/.local/bin/pet-yazi` 绑定的壳层包装函数（或将输出粘贴到 `~/.zshrc` 避免启动 fork）：

```zsh
# 动态加载（~/.zshrc）
eval "$("$HOME/.local/bin/pet-yazi" init zsh --bin "$HOME/.local/bin/pet-yazi")"
```

或者直接将生成的静态 `p()` 函数写入 `~/.zshrc`：

```zsh
function p() {
  if [ "$#" -eq 1 ] && [ "$1" = "save" ]; then
    local last="$(fc -ln -1 -1 2>/dev/null)"
    if [ -n "$last" ]; then
      "$HOME/.local/bin/pet-yazi" save -- "$last"
    else
      "$HOME/.local/bin/pet-yazi" save
    fi
    return $?
  fi
  local tmp="$(mktemp -t "pet-cmd.XXXXXX")" || return 1
  trap 'rm -f -- "$tmp"' EXIT INT TERM
  "$HOME/.local/bin/pet-yazi" --cmd-file="$tmp" "$@"
  local ret=$?
  if [ -s "$tmp" ]; then
    local mode=""
    IFS= read -r mode < "$tmp"
    local cmd="$(tail -n +2 "$tmp")"
    rm -f -- "$tmp"
    trap - EXIT INT TERM
    if [ "$mode" = "EXEC" ]; then
      print -s -- "$cmd"
      eval "$cmd"
      return $?
    else
      print -z -- "$cmd"
      return 0
    fi
  fi
  rm -f -- "$tmp"
  trap - EXIT INT TERM
  return $ret
}
```

重新加载配置后即可使用：
- **`p`**：打开 TUI 并直接进入过滤态
- **`p docker ps`** / **`p #pio run`**：带初始关键词打开 TUI
- **`p save`**：将上一条终端命令预填到 Vim 模板中保存为片段

### 方式二：直接安装为 `pet`

```bash
go install .
```

在对应 Shell 配置中加入初始化脚本：
- **Zsh** (`~/.zshrc`)：`eval "$(pet init zsh)"`
- **Bash** (`~/.bashrc`)：`eval "$(pet init bash)"`
- **Fish** (`~/.config/fish/config.fish`)：`pet init fish | source`
- **PowerShell** (`$PROFILE`)：`Invoke-Expression (& pet init pwsh | Out-String)`

## 开发与测试

```bash
go test -race -timeout 30s ./...
go vet ./...
go build -o pet-yazi .
```

## 致谢与协议

- 上游项目：[knqyf263/pet](https://github.com/knqyf263/pet)
- 开发方式：Vibe Coding（使用 **Neon** 模型）
- 开源协议：遵循原项目 [MIT License](LICENSE)
