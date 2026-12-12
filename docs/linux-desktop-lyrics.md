# Linux 桌面歌词：依赖、安装与限制

**运行 Lilt 需要 GTK 4.14 或更高版本**。在 KDE Plasma Wayland 等支持 layer-shell 的桌面上，还建议安装 **`gtk4-layer-shell`**，以便拖动歌词并在重新开启时恢复位置和宽度。X11 不使用该库，原生 GNOME Wayland 不提供对应协议。

## 最低系统版本

下表按发行版官方仓库提供的 GTK 版本确定最低门槛（核对日期：2026-12-12）。建议使用仍在维护的版本。缺少 `gtk4-layer-shell` 不影响 Lilt 启动，但在 Wayland 下无法保证歌词的精确定位和层级。

| 发行版 | 最低版本 | 该版本的 GTK | `gtk4-layer-shell` 供应情况 |
| --- | --- | --- | --- |
| Fedora | 40 | 4.14.2 | 官方仓库提供；40 已停止维护 |
| RHEL / Rocky Linux / AlmaLinux | 10.0 | 4.16.7 | 本次在 EL 10 的 AppStream 和 EPEL 中未找到，见下方 COPR 示例 |
| Debian Stable | 13（Trixie） | 4.18.6 | 官方仓库提供 |
| Ubuntu LTS | 24.04 LTS | 4.14.2 | 24.04 LTS 官方仓库未提供；26.04 LTS 的 `Universe` 提供 |
| openSUSE Leap | 16.0 | 4.18.6 | 16.0、16.1 的官方 OSS 仓库均未找到 |

验证环境：**AlmaLinux 10.3 x86_64、KDE Plasma Wayland、150% 缩放、GTK 4.16.7、gtk4-layer-shell 1.3.0**。人工验证了任务栏避让、右键菜单层级、暂停播放时的锁定穿透与解锁交互，以及锁定和未锁定状态下的位置记忆。原生窗口探针还验证了调宽和重启后的布局恢复。

## 运行依赖

| 组件 | 用途 | 是否需要单独安装 |
| --- | --- | --- |
| GTK 4.14+ / GDK（`libgtk-4.so.1`） | 原生窗口、显示器逻辑坐标和鼠标输入 | Linux 图形界面的基础依赖 |
| GLib / GIO、Cairo、Wayland 客户端库 | 基础运行库、输入区域和桌面通信 | 通常随 GTK 4 或 layer-shell 一同安装 |
| **gtk4-layer-shell**（`libgtk4-layer-shell.so.0`） | Wayland 面板定位、拖拽与层级控制 | **Wayland 下推荐安装**；还需要合成器提供 `zwlr_layer_shell_v1` |
| 用户会话 D-Bus 与运行中的 Plasma Shell | 查询 KDE 任务栏所在屏幕、边缘和厚度 | KDE 桌面通常已提供；仅用于 KDE 任务栏区域避让 |
| 用户会话 D-Bus 与支持 StatusNotifierItem 的托盘宿主 | 系统托盘图标和托盘解锁入口 | **可选**；无托盘时仍可从主窗口解锁歌词 |

**依赖说明：**

- **版本要求**：旧版 GTK 3 的 `gtk-layer-shell`（`libgtk-layer-shell.so.0`）不能替代 `gtk4-layer-shell`。两者可共存，不必卸载其他程序使用的旧库。
- **仅需运行时**：运行预编译的 Lilt 不需要安装 Go、C 编译器或 `-dev` / `-devel` 开发包。
- **无需 WebKitGTK**：当前应用使用原生界面（`mygo.json` 中 `linux.webview` 为 `false`），不要求为桌面歌词另装 WebKitGTK。
- **无需 `qdbus` 命令**：KDE 面板读取直接通过 GIO / D-Bus 完成，**无需安装 `qdbus` 命令**。
- **系统托盘**：MyGo 直接通过会话 D-Bus 注册 `org.kde.StatusNotifierItem`，无需安装 GTK 3 的 AppIndicator 库。若没有托盘图标，请检查桌面面板是否启用了兼容的托盘宿主。
- **范围说明**：本文仅列出与图形界面和桌面歌词相关的依赖，并非音频或其他可选功能的完整依赖清单。

## 安装依赖

按发行版选择下面一组命令。仅在桌面支持 layer-shell 时，才需要安装可选的歌词定位库。

### Fedora

```bash
sudo dnf install gtk4
# 可选：Wayland 歌词定位
sudo dnf install gtk4-layer-shell
```

[Fedora 软件包](https://packages.fedoraproject.org/pkgs/gtk4-layer-shell/gtk4-layer-shell/) · [版本维护周期](https://docs.fedoraproject.org/en-US/releases/eol/)

### RHEL / Rocky Linux / AlmaLinux

EL 10 的 AppStream 提供 GTK 4。先安装 GTK，再查询已启用的软件源：

```bash
sudo dnf install gtk4
dnf list --showduplicates gtk4-layer-shell
```

如果已找到对应架构的软件包，直接运行 `sudo dnf install gtk4-layer-shell`。

**可选：AlmaLinux 10.3 x86_64 实测示例。** 若仓库缺少该包，可按需启用 [yselkowitz/wlroots-epel](https://download.copr.fedorainfracloud.org/results/yselkowitz/wlroots-epel/epel-10-x86_64/) 第三方 COPR。本次使用的是 `gtk4-layer-shell-1.3.0-2.el10`。

```bash
sudo dnf install epel-release dnf-plugins-core
sudo dnf copr enable yselkowitz/wlroots-epel epel-10-x86_64
sudo dnf install gtk4-layer-shell
```

该 COPR 由社区维护，不属于 EPEL 正式仓库。`epel-10-x86_64` 仅适用于 EL 10 x86_64。RHEL 和 Rocky Linux 的 EPEL、CRB 启用方式请参照 [EPEL 官方指南](https://docs.fedoraproject.org/en-US/epel/getting-started/)。

### Debian Stable

Debian 13（Trixie）的官方仓库同时提供 [GTK 4](https://packages.debian.org/trixie/libgtk-4-1) 和 [GTK 4 Layer Shell](https://packages.debian.org/trixie/libgtk4-layer-shell0)。

```bash
sudo apt update
sudo apt install libgtk-4-1
# 可选：Wayland 歌词定位
sudo apt install libgtk4-layer-shell0
```

### Ubuntu LTS

[24.04 LTS](https://packages.ubuntu.com/noble/libgtk-4-1) 和 26.04 LTS 均可安装 GTK 4：

```bash
sudo apt update
sudo apt install libgtk-4-1
```

**26.04 LTS** 用户启用 `Universe` 后，可再安装 [libgtk4-layer-shell0](https://packages.ubuntu.com/resolute/libgtk4-layer-shell0)。24.04 LTS 的官方仓库没有这个包，请跳过此步。

```bash
sudo apt install libgtk4-layer-shell0
```

### openSUSE Leap

Leap 16.0 和 16.1 均提供 GTK 4。先安装 GTK，再查询当前软件源是否提供 GTK 4 版 layer-shell：

```bash
sudo zypper refresh
sudo zypper install libgtk-4-1
zypper search -s libgtk4-layer-shell0
```

仅当[对应 Leap 版本的软件源](https://software.opensuse.org/package/gtk4-layer-shell)提供匹配的软件包时，才运行 `sudo zypper install libgtk4-layer-shell0`。注意区分 GTK 3 版的 `libgtk-layer-shell0`。

### 滚动发行版

- **Arch Linux**：`sudo pacman -S gtk4 gtk4-layer-shell`
- **openSUSE Tumbleweed**：`sudo zypper install libgtk-4-1 libgtk4-layer-shell0`

## 安装后检查与使用

安装完系统依赖后，**请从托盘完全退出 Lilt，再重新启动**。仅关闭主窗口可能仍留有后台进程；进程首次启动探测 layer-shell 后，不会在运行期间自动热加载新安装的动态库。

常见 glibc 发行版可检查动态库缓存：

```bash
ldconfig -p | grep -F 'libgtk4-layer-shell.so.0'
```

看到 `libgtk4-layer-shell.so.0` 仅表示动态库已进入系统缓存。若已安装 `wayland-info`，运行 `wayland-info | grep -F zwlr_layer_shell_v1` 可检查当前合成器是否提供协议。

检查当前桌面会话信息：

```bash
printf '会话类型：%s\n桌面：%s\nWayland 显示：%s\nGTK 后端覆盖：%s\n' \
  "$XDG_SESSION_TYPE" "$XDG_CURRENT_DESKTOP" "$WAYLAND_DISPLAY" "$GDK_BACKEND"
```

Wayland 会话下通常可看到 `wayland` 和非空的 `WAYLAND_DISPLAY`。注意：若设置了 `GDK_BACKEND=x11`，GTK 应用会强制选择 X11 路径，因此不能仅凭会话名称认定应用正运行在原生 Wayland 下。

将下载的 `install.sh` 和匹配架构的 `.tar.gz` 放在同一目录后，可在该目录下运行：

```bash
sh install.sh
```

脚本会优先查找同目录下版本与架构匹配的本地压缩包，并安装到当前用户的 `~/.local/lilt.app`，无需 `sudo`；若找不到匹配的本地压缩包，脚本会尝试联网下载（若要确保安装指定的本地修复包，可显式传入压缩包路径）。应用安装脚本不会自动配置第三方源或安装本文列出的可选依赖；使用 `.deb` 安装时同样不能假定系统已安装 layer-shell 这一可选库。

开启桌面歌词后，将鼠标移到**未锁定**的歌词区域即可显示工具栏并拖拽位置；点击**锁定**后，鼠标事件将穿透到下方窗口。解锁入口有两个：

- **主窗口底部播放栏**：右键点击「桌面歌词」按钮（无系统托盘时仍可使用此入口）。
- **系统托盘**：右键点击应用图标，选择「解锁桌面歌词」。

在支持定位的环境下，拖动或调整宽度后，关闭再打开桌面歌词应保留水平位置、底边和宽度。歌词行数变化时，高度会自动调整。旧版若未记住上次移动的位置，升级后重新拖动一次即可，无需删除 `window-state.json`。

## 兼容范围

| 功能 | 代码适用范围 | 缺少条件时的行为 |
| --- | --- | --- |
| Wayland 精确定位、拖拽与位置恢复 | 已安装 `gtk4-layer-shell`，且合成器支持 layer-shell | 退回普通窗口，出现位置由合成器决定，无法保证恢复原位置 |
| 分数缩放下的屏幕边界 | 使用 GTK 4 的 GDK 显示器逻辑坐标 | 显示器配置变化后会尝试将歌词限制在可用区域内 |
| 歌词与弹出菜单的层级 | layer-shell 路径下使用 TOP 层 | 无 layer-shell 时沿用普通窗口行为，具体顺序取决于桌面环境 |
| 锁定后的鼠标穿透 | Linux GTK 4 的 X11 / Wayland 后端 | 由框架保留锁定输入状态，在窗口重新映射（remap）时重新应用 |
| 任务栏区域避让 | **KDE Plasma Wayland**，且可访问 Plasma 的会话 D-Bus 接口 | 使用原有工作区边界，无法保证避让任务栏 |

layer-shell 上游列出的支持环境包括 KDE Plasma Wayland 和 Sway 等 wlroots 合成器；**原生 GNOME Wayland 不提供该协议**。安装动态库不能替合成器增加协议支持。X11 不使用 layer-shell。[上游支持环境说明](https://github.com/wmww/gtk4-layer-shell#supported-desktops)

## 限制与局限

1. **人工验证范围有限。** 除文首所列环境外，其他发行版、X11、其他 Wayland 合成器、ARM64 及多显示器组合仍需对应环境验证。
2. **任务栏避让并非通用 Wayland 能力。** 当前 KDE 适配要求 `XDG_CURRENT_DESKTOP` 包含 `KDE`，并能访问 `org.kde.plasmashell`。若查询失败、会话接口受限或使用其他桌面，将保留原有边界；这不会阻止应用启动，但歌词可能会覆盖任务栏。
3. **面板几何采用近似边缘区域。** 程序根据 Plasma 面板所在屏幕、边缘和厚度，直接预留整条对应屏幕边缘，不会按短面板的实际长度逐像素避让。自动隐藏面板同样会预留区域（不跟踪显示动画和实时可见性）；浮动面板间距、特殊布局或第三方面板不保证精确匹配。面板配置约每两秒查询一次，修改配置后可能短暂使用旧边界。
4. **Wayland 拖动限制在当前输出内。** layer-shell 拖拽使用窗口内的指针坐标，目前不能保证像 X11 普通窗口那样直接拖过显示器边界。显示器变化时会尝试把窗口限制到可达区域，但混合缩放、热插拔及多任务栏组合尚未完成全面人工验证。
5. **置顶不等于覆盖所有窗口。** 歌词使用 `TOP` 层，以便让弹出菜单位于其上方。合成器仍决定最终层级，活动的全屏窗口可能会盖住歌词；本轮适配不承诺在所有全屏应用上方显示。
6. **库和桌面接口必须对运行进程可见。** 容器、Flatpak、Snap 等隔离环境可能看不到宿主机的动态库或 Plasma D-Bus 接口；本文未提供这些环境的打包与权限适配。请勿通过 `sudo` 启动桌面应用来替代正常的用户会话。
7. **安装包与系统依赖分别维护。** 当前安装包不捆绑 GTK、`gtk4-layer-shell` 或完整桌面环境。第三方软件源的可用性、版本兼容和后续更新由各仓库维护；无匹配包时不能用其他 EL 大版本或其他 CPU 架构的 RPM 替代。

## 故障反馈

出现定位、层级或鼠标穿透问题时，提交反馈请尽量提供以下信息：

- **基础环境**：发行版及版本、桌面 / 合成器及版本、会话类型（X11 或 Wayland）、CPU 架构。
- **显示与依赖**：显示缩放比例、显示器数量、GTK 4 和 `gtk4-layer-shell` 包版本。
- **复现条件**：问题发生在锁定还是解锁状态？是否在重新开启歌词、重启应用或改变显示设置后出现？（这有助于区分窗口生命周期问题和坐标问题）。

维护者可使用隔离配置的离线探针复查，不会影响正常应用的数据：

```bash
WAYLAND_DEBUG=1 go run ./cmd/desktop-lyrics-probe \
  -output /tmp/lilt-lyrics-check -duration 23s -check \
  2>/tmp/lilt-lyrics-wayland.log
```

此命令需要项目源码和对应要求的 Go 版本，执行后会打开验证窗口。请结合以下记录检查：

- `native-report.json`：比较 `locked-moved`、`reopened`、`restored-locked` 中的 `bounds`。在显示器和工作区不变时，`X`、`Width` 和 `Y + Height` 应保持一致。
- `data/window-state.json`：`desktop-lyrics` 不应再带有 `fullScreen: true`。探针最后会主动将窗口移至工作区底边，因此文件中的最终坐标与中途移动后的坐标可以不同。
- Wayland 日志：从最近一次 `get_layer_surface` 找到歌词的 `wl_surface`。检查 `locked`、`unlocked`、`restored-locked` 以及最后的 `idle-locked`、`idle-unlocked` 阶段。每次切换后，该窗口应在下一次操作前发出 `set_input_region` 和 `commit`，锁定时设置空区域，解锁时传入 `nil` 恢复输入。
- 人工复查：暂停播放，保持歌词位置不变，右键点击播放栏的「桌面歌词」按钮切换锁定状态。锁定后应能点击下方窗口；解锁后鼠标移入应显示工具栏并能拖动，无需恢复播放。
