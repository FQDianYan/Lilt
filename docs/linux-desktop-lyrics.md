# Linux 桌面歌词：依赖、安装与限制

本文适用于使用 MyGo 1.0 和 GTK 4 的 Lilt。**运行 Lilt 需要 GTK 4.14 或更高版本**。在 KDE Plasma Wayland 等支持 layer-shell 的桌面上，还建议安装 **`gtk4-layer-shell`**，以便拖动歌词并在重新开启时恢复位置和宽度。包名及软件源示例更新于 **2026-12-12**。

验证环境：**AlmaLinux 10.3 x86_64、KDE Plasma Wayland、150% 缩放、GTK 4.16.7、gtk4-layer-shell 1.3.0**。人工验证了任务栏避让、右键菜单层级和锁定后的鼠标穿透；原生窗口探针验证了移动、调宽、关闭重开及重启后的布局恢复。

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
- **范围说明**：本文仅列出与图形界面和桌面歌词相关的依赖，并非音频或其他可选功能的完整依赖清单。

## 安装依赖

请在终端中根据你当前使用的**发行版、系统版本及 CPU 架构**选择对应的示例执行，不需要把所有示例执行一遍。

### RPM 体系：Fedora、RHEL 兼容发行版与 openSUSE

以下发行版虽然均使用 RPM 包格式，但包名、包管理器和软件源互不通用。Fedora / RHEL 兼容发行版请使用下面的 DNF 示例，openSUSE 请使用 Zypper 示例，**切勿互相套用软件源或混装不同发行版的 RPM 包**。

#### Fedora

```bash
sudo dnf install gtk4 gtk4-layer-shell
```

Fedora 官方仓库直接提供 `gtk4-layer-shell`；Enterprise Linux 的包供应与 Fedora 不同，不能直接套用 Fedora 版本的 RPM。[Fedora 软件包页面](https://packages.fedoraproject.org/pkgs/gtk4-layer-shell/gtk4-layer-shell/)

#### AlmaLinux / Rocky Linux 等 Enterprise Linux 兼容发行版

可先查询当前已启用的软件源及可用包：

```bash
dnf repolist --enabled
dnf list --showduplicates gtk4 gtk4-layer-shell
```

确认 GTK 版本满足 4.14 且仓库提供相应的运行库后，执行：

```bash
sudo dnf install gtk4 gtk4-layer-shell
```

RHEL 官方系统启用 EPEL 的方式可能有所不同，请按 [EPEL 官方快速入门](https://docs.fedoraproject.org/en-US/epel/getting-started/) 配置。上面的命令不代表所有 EL 版本的 EPEL 均已收录该包。

**AlmaLinux 10.3 x86_64 实测示例：** 本次验证使用 AppStream 的 `gtk4` 和第三方 COPR 的 `gtk4-layer-shell-1.3.0-2.el10`。如果已启用下面的 COPR，只需执行上面的安装命令。

```bash
sudo dnf install gtk4 epel-release dnf-plugins-core
sudo dnf copr enable yselkowitz/wlroots-epel epel-10-x86_64
sudo dnf install gtk4-layer-shell
```

AlmaLinux 10 已默认启用 CRB；如果系统管理员曾手动关闭它，应先检查自身的软件源配置。[AlmaLinux CRB 说明](https://almalinux.org/blog/2025-09-08-enabling-crb-by-default-for-almalinux10/)

> **第三方源说明**：`yselkowitz/wlroots-epel` 是社区维护的第三方源，**不是 AlmaLinux 官方源或 EPEL 正式仓库**。是否信任并长期启用该源由用户自行决定；启用后也可能影响该源中其他同名包的安装和更新。`epel-10-x86_64` 仅适用于对应的 EL10 x86_64 构建，不应原样用于 EL9、Fedora 或 ARM64。若该源不可用，应查询匹配当前版本的其他来源，或按上游说明自行编译构建。[已核对的 EL10 构建目录](https://download.copr.fedorainfracloud.org/results/yselkowitz/wlroots-epel/epel-10-x86_64/)、[DNF COPR 插件说明](https://dnf-plugins-core.readthedocs.io/en/latest/copr.html)

#### openSUSE Tumbleweed / Leap

先检查对应版本的软件源是否提供 GTK 4.14+ 及 `libgtk4-layer-shell0`：

```bash
zypper repos -u
zypper search -s libgtk-4-1 libgtk4-layer-shell0
```

存在匹配的软件包时，安装示例为：

```bash
sudo zypper refresh
sudo zypper install libgtk-4-1 libgtk4-layer-shell0
```

Tumbleweed 与 Leap 不同版本的仓库、包版本及支持架构可能不同。请查询[对应系统的包信息](https://software.opensuse.org/package/gtk4-layer-shell)，不要将 Tumbleweed 源加到 Leap 或套用前面的 EL10 COPR 示例。

> **注**：此处的“RPM 体系”仅指**系统依赖的安装方式**。安装 Lilt 本体请使用本项目的 Linux `.tar.gz` 和 `install.sh`；切勿将构建生成的 `.deb` 包直接交给 DNF 或 Zypper 安装。

### Debian / Ubuntu 系

Debian 13、Ubuntu 26.04 的安装示例（Ubuntu 需要启用 `Universe`）：

```bash
sudo apt update
sudo apt install libgtk-4-1 libgtk4-layer-shell0
```

其他版本先检查候选版本：

```bash
apt-cache policy libgtk-4-1 libgtk4-layer-shell0
```

Debian 12 默认的 [GTK 4 版本](https://packages.debian.org/bookworm/libgtk-4-1) 低于 4.14。Ubuntu 24.04 的官方包索引未列出 `libgtk4-layer-shell0`；缺少该库时仍可运行满足 GTK 版本要求的 Lilt，但原生 Wayland 下无法保证歌词定位。参见 [Debian 软件包](https://packages.debian.org/trixie/libgtk4-layer-shell0) 和 [Ubuntu 版本列表](https://packages.ubuntu.com/libgtk4-layer-shell0)。

### Arch 系

```bash
sudo pacman -Syu gtk4 gtk4-layer-shell
```

Arch 的包位于官方 `Extra` 仓库；衍生发行版应使用各自的软件源，切勿直接混用其他发行版的仓库。[Arch gtk4-layer-shell 包](https://archlinux.org/packages/extra/x86_64/gtk4-layer-shell/)

### 可选：系统托盘

MyGo 直接通过会话 D-Bus 注册 `org.kde.StatusNotifierItem`，不需要单独安装 GTK 3 的 AppIndicator 库。若没有托盘图标，请检查桌面面板是否启用了兼容的托盘宿主。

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
