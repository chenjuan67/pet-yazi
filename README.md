<div align="center">
  <img src="doc/logo.svg" alt="pet-yazi logo" width="160" />
  <h1>pet-yazi</h1>
  <p>基于 <a href="https://github.com/knqyf263/pet">knqyf263/pet</a> 改造的独立 <strong>Yazi 风格三栏 TUI</strong> 命令行片段管理器（Go + Bubble Tea + Lip Gloss）</p>
</div>

> **Vibe Coding 说明**：本项目通过 **Vibe Coding** 方式开发完成，由 **Neon** 模型协作设计与生成。

---

## 核心特性

### 1. 独立 Yazi 风格三栏 TUI（零 Yazi 插件耦合）
- **三栏 Miller Columns 布局**：
  - **左栏（分类与标签）**：内置 `All`、`Recent`、`Project` 视图与自动聚合的标签列表（亮粉紫斜体、无 `#` 前缀）。
  - **中栏（片段列表）**：描述采用与右栏一致的柔和绿加粗，搭配暗底亮粉紫斜体胶囊标签高对比区分，支持 `Space`/`v` 批量多选（`▎` 标记）与项目级 `*` 标识。
  - **右栏（预览与类 Vim 内联编辑）**：预览态支持 `<param>` 高亮、基于显示列宽（`go-runewidth`）的自动硬换行与 Which-key 浮层；在中栏按 **`l`** 可直接切入右栏用类 Vim 方式编辑（`V-N`/`V-I`/`V-C` 模式，支持 `j`/`k`/`gg`/`G`/`i`/`a`/`c`/`dd`/`u`、`jk` 快速退回 Normal、`:w`/`:wq`/`:q!` 与 `Ctrl+S` 原地保存）。
- **底部状态栏**：单行模式胶囊（`NOR` / `SEL N` / `FLT` / `FND` / `PRM` / `NEW` / `DEL`）、文件名/命中提示、当前排序模式与游标位置。

### 2. 对齐 Yazi 的原生键位交互
- **`h` / `j` / `k` / `l`**：左中栏焦点切换与列表上下**首尾循环**移动。
- **`f`（Filter，临时过滤）**：非持久化，每次按 `f` 空白开始；输入态按 `Esc` 立即取消并恢复列表；切换分类自动清空。左栏仅过滤 Tag，中栏仅过滤「描述 + Tag」。
- **`/` 与 `?`（Find，原地查找跳转）**：不隐藏任何行，实时高亮匹配项并跳到最近命中处；退出输入态后用 **`n` / `N`** 在命中项间循环跳转。
- **`g`（Goto）与 `s`（Sort）**：右下角弹出 Which-key 提示框，支持快速跳转到 `All`/`Project`/`Recent`/`Tags` 或切换 `frecency`/`description`/`command`/`recency` 排序。

### 3. 双键分流 + `p` 壳层无缝集成
- **`Enter`（默认上屏不执行）**：通过 `p` 壳层函数将选中命令直接放入当前 Shell 命令行缓冲区（Zsh 使用 `print -z`，Fish 使用 `commandline -r`，Bash 使用 Readline 预填编辑），方便二次修改后再自己回车执行。
- **`x`（立即执行）**：直接交由当前父 Shell 执行并写入 Shell 历史（`cd` / `export` 直接生效）。

### 4. CLI 与参数模板引擎增强
- **CRUD 与输出**：新增 `pet delete`（别名 `rm`）、`pet prev`（重跑上次命令）、`pet new` 非交互标志（`-d` / `--tags` / `--shell` / `--workdir` + 管道 stdin），以及 `list` / `search` 的 `--json` / `--yaml` 输出。
- **参数引擎升级**：支持转义 `\<...\>`、可选参数 `<param?=default>`、动态命令候选 `<param=$(cmd)>` 与环境变量默认值。
- **上下文感知**：支持 `frecency` 智能排序、向上自动发现项目级 `.pet.toml`（至 `.git` 根目录），以及单条片段自定义 `shell` 与 `workdir`。

---

## TUI 键位速查

| 按键 | 功能 | 说明 |
| --- | --- | --- |
| `h` / `l` | 三栏焦点切换 | 左栏 ⇄ 中栏 ⇄ 右栏（中栏按 `l` 进入右栏类 Vim 内联编辑） |
| `j` / `k` | 上下移动 | 支持首尾循环 |
| `Enter` | 上屏不执行 | 放入命令行缓冲区（有参数时先填参数）；左栏按 `Enter` 确认标签并切到中栏 |
| `x` | 立即执行 | 在父 Shell 中直接运行并记入历史 |
| `f` | 临时过滤（Filter） | 隐藏不匹配项；左栏仅匹配 Tag，中栏仅匹配「描述 + Tag」 |
| `/` / `?` | 原地查找（Find） | 正向/反向高亮跳转，不隐藏列表；配合 `n` / `N` 跳转 |
| `Space` / `v` | 多选 | 勾选多条片段批量上屏、执行、复制或删除 |
| `g` | Goto 菜单 | `gg` 顶、`ga` 全部、`gp` 项目、`gr` 最近、`gt` 标签 |
| `s` | Sort 菜单 | `sf` Frecency、`sd` 描述、`sc` 命令、`sr` 最近添加 |
| `a` / `e` / `y` / `d` | 新建 / 编辑 / 复制 / 删除 | 均在 TUI 内无缝完成 |
| `p` | 重跑上次命令 | 复用最近一次执行记录 |
| `Esc` / `q` | 取消 / 退出 | `Esc` 按「多选 → 过滤 → 查找高亮 → 退出」逐级清除 |

---

## 编译与安装

需要 Go 1.21+。

### 方式一：与原版 `pet` 共存（推荐）

保留你原有的 `pet` 作为保底，将新版编译为 `~/.local/bin/pet-yazi`（两者默认共享 `~/.config/pet/snippet.toml`）：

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

---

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
