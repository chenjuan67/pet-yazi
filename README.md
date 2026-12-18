<div align="center">
  <img src="doc/logo.svg" alt="pet-yazi logo" width="160" />
  <h1>pet-yazi</h1>
  <p>基于 <a href="https://github.com/knqyf263/pet">knqyf263/pet</a> 改造的独立 <strong>Yazi 风格三栏 TUI</strong> 命令行片段管理器</p>

  <p>
    <img src="https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.21+" />
    <img src="https://img.shields.io/badge/TUI-Bubble%20Tea-f5c2e7?style=flat-square&labelColor=313244" alt="Bubble Tea" />
    <img src="https://img.shields.io/badge/License-MIT-a6e3a1?style=flat-square&labelColor=313244" alt="MIT License" />
    <img src="https://img.shields.io/badge/Vibe%20Coding-Neon-ff87ff?style=flat-square&labelColor=313244" alt="Vibe Coding with Neon" />
  </p>
</div>

> **Vibe Coding 说明**：本项目基于 [knqyf263/pet](https://github.com/knqyf263/pet) 通过 **Vibe Coding** 方式开发完成，核心代码、交互设计与 SVG 图标均由 **Neon** 模型协作生成。

## 界面预览

### 三栏 Miller Columns 视图（柔和绿描述 + 亮粉紫胶囊标签）
<div align="center">
  <img src="doc/preview-miller.png" alt="pet-yazi 三栏 TUI 预览" width="92%" />
</div>

### 右栏类 Vim 内联编辑器（`l` 进入，`V-N` / `V-I` / `jk` / `:wq`）
<div align="center">
  <img src="doc/preview-vim-editor.png" alt="pet-yazi 右栏类 Vim 编辑器预览" width="92%" />
</div>

## 核心特性

### 1. 独立 Yazi 风格三栏 TUI（零 Yazi 插件耦合）
- **左栏（分类与标签）**：内置 `All`、`Recent`、`Project` 视图与自动聚合的标签列表（亮粉紫斜体、无 `#` 前缀）。
- **中栏（片段列表）**：动态双行布局（有标签时第 1 行柔和绿加粗描述、第 2 行暗底亮粉紫斜体胶囊标签，选中仅高亮描述行；无标签时占 1 行），支持 <kbd>Space</kbd>/<kbd>v</kbd> 批量多选（`▎` 标记）与项目级 `*` 标识。
- **右栏（预览）**：支持 `<param>` 高亮、基于显示列宽（`go-runewidth`）的长命令与中文宽字符硬换行、`J`/`K`（或 `Ctrl+D`/`Ctrl+U`）滚屏及右下角 Which-key 浮层；在中栏按 <kbd>l</kbd> 可像 Yazi 一样唤起本地 `$EDITOR`/`vim` 编辑当前单条片段的原始 TOML，保存退出后校验合法并原子写回原文件、无缝回到 TUI。
- **底部状态栏**：单行模式胶囊（`NOR` / `SEL N` / `FLT` / `FND` / `PRM` / `DEL` / `ERR`）、文件名/命中提示、当前排序模式与游标位置。

### 2. 对齐 Yazi 的原生键位交互
- **导航与编辑**：<kbd>h</kbd> / <kbd>l</kbd> 在 `左栏 ⇄ 中栏` 间切换；在中栏按 <kbd>l</kbd> 唤起 `$EDITOR` 编辑当前单条 TOML，按 <kbd>e</kbd> 打开整份来源 TOML；<kbd>j</kbd> / <kbd>k</kbd> 支持首尾循环。
- **<kbd>f</kbd>（Filter，临时过滤）**：非持久化，每次按 <kbd>f</kbd> 空白开始；输入态按 <kbd>Esc</kbd> 立即取消并恢复列表；切换分类自动清空。左栏仅过滤 Tag，中栏仅过滤「描述 + Tag」。
- **<kbd>/</kbd> 与 <kbd>?</kbd>（Find，原地查找跳转）**：不隐藏任何行，实时高亮匹配项并跳到最近命中处；退出输入态后用 <kbd>n</kbd> / <kbd>N</kbd> 在命中项间循环跳转。
- **<kbd>g</kbd>（Goto）与 <kbd>s</kbd>（Sort）**：右下角弹出 Which-key 提示框，支持快速跳转分类或切换 `frecency` / `description` / `command` / `recency` 排序。

### 3. 双键分流 + `p` 壳层无缝集成

```mermaid
flowchart LR
    A["终端输入 p"] --> B["pet-yazi 三栏 TUI"]
    B -- "按 Enter (默认)" --> C["写入 INSERT 标记"]
    B -- "按 x (立即执行)" --> D["写入 EXEC 标记"]
    C --> E["Zsh print -z / Fish commandline -r<br/>命令上屏到提示符，可编辑后再回车"]
    D --> F["写入 Shell 历史并 eval 执行<br/>cd / export 在父 Shell 直接生效"]
```

### 4. CLI 与参数模板引擎增强
- **CRUD 与输出**：新增 `pet delete`（别名 `rm`）、`pet prev`（重跑上次命令）、`pet new` 非交互标志（`-d` / `--tags` / `--shell` / `--workdir` + 管道 stdin），以及 `list` / `search` 的 `--json` / `--yaml` 输出。
- **参数引擎升级**：支持转义 `\<...\>`、可选参数 `<param?=default>`、动态命令候选 `<param=$(cmd)>` 与环境变量默认值。
- **上下文感知**：支持 `frecency` 智能排序、向上自动发现项目级 `.pet.toml`（至 `.git` 根目录），以及单条片段自定义 `shell` 与 `workdir`。

## TUI 键位速查

| 按键 | 功能 | 说明 |
| --- | --- | --- |
| <kbd>h</kbd> / <kbd>l</kbd> | 切换栏 / 外部编辑单条 | 左栏 ⇄ 中栏；中栏按 <kbd>l</kbd> 用 `$EDITOR`/`vim` 编辑当前单条 TOML（校验合法后原子写回并无缝回 TUI） |
| <kbd>j</kbd> / <kbd>k</kbd> | 上下移动 | 支持首尾循环（<kbd>J</kbd>/<kbd>K</kbd> 或 <kbd>Ctrl</kbd>+<kbd>D</kbd>/<kbd>U</kbd> 滚动右栏预览） |
| <kbd>Enter</kbd> | 上屏不执行 | 放入命令行缓冲区（有参数时先填参数）；左栏按 <kbd>Enter</kbd> 确认标签并切到中栏 |
| <kbd>x</kbd> | 立即执行 | 在父 Shell 中直接运行并记入历史 |
| <kbd>f</kbd> | 临时过滤（Filter） | 隐藏不匹配项；左栏仅匹配 Tag，中栏仅匹配「描述 + Tag」 |
| <kbd>/</kbd> / <kbd>?</kbd> | 原地查找（Find） | 正向/反向高亮跳转，不隐藏列表；配合 <kbd>n</kbd> / <kbd>N</kbd> 跳转 |
| <kbd>Space</kbd> / <kbd>v</kbd> | 多选 | 勾选多条片段批量上屏、执行、复制或删除 |
| <kbd>g</kbd> | Goto 菜单 | <kbd>g</kbd><kbd>g</kbd> 顶、<kbd>g</kbd><kbd>a</kbd> 全部、<kbd>g</kbd><kbd>p</kbd> 项目、<kbd>g</kbd><kbd>r</kbd> 最近、<kbd>g</kbd><kbd>t</kbd> 标签 |
| <kbd>s</kbd> | Sort 菜单 | <kbd>s</kbd><kbd>f</kbd> Frecency、<kbd>s</kbd><kbd>d</kbd> 描述、<kbd>s</kbd><kbd>c</kbd> 命令、<kbd>s</kbd><kbd>r</kbd> 最近添加 |
| <kbd>a</kbd> / <kbd>e</kbd> / <kbd>y</kbd> / <kbd>d</kbd> | 新建 / 整文件编辑 / 复制 / 删除 | <kbd>a</kbd> 用外部编辑器打开 TOML 模板新建片段；<kbd>e</kbd> 打开整份来源 TOML，退出后自动重载 |
| <kbd>t</kbd> / <kbd>p</kbd> | 信任项目文件 / 重跑上次命令 | 对 `.pet.toml` 按 <kbd>t</kbd> 信任动态参数与自定义 Shell |
| <kbd>Esc</kbd> / <kbd>q</kbd> | 取消 / 退出 | <kbd>Esc</kbd> 按「多选 → 过滤 → 查找高亮 → 退出」逐级清除 |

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

在 `~/.zshrc` 中添加静态 `p()` 包装函数（零启动 fork 开销）：

```zsh
function p() {
	local tmp="$(mktemp -t "pet-cmd.XXXXXX")"
	"$HOME/.local/bin/pet-yazi" --cmd-file="$tmp" "$@"
	local ret=$?
	if [ -s "$tmp" ]; then
		local mode=""
		IFS= read -r mode < "$tmp"
		local cmd="$(tail -n +2 "$tmp")"
		rm -f "$tmp"
		if [ "$mode" = "EXEC" ]; then
			print -s -- "$cmd"
			eval "$cmd"
			return $?
		else
			print -z -- "$cmd"
			return 0
		fi
	fi
	rm -f "$tmp"
	return $ret
}
```

重新加载配置后即可用 **`p`** 启动新版 TUI，原版 **`pet`** 保持不变。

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
go test ./...
go vet ./...
go build -o pet-yazi .
```

## 致谢与协议

- 上游项目：[knqyf263/pet](https://github.com/knqyf263/pet)
- 开发方式：Vibe Coding（使用 **Neon** 模型）
- 开源协议：遵循原项目 [MIT License](LICENSE)
