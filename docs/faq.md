# 常见问题

先看两个地方，多数问题能定位：面板的检查清单页（逐项报状态和处理提示），以及服务日志 `sudo journalctl -u fragpanel -n 100 --no-pager`。

## 面板打不开 / 健康检查不过

```sh
sudo systemctl status fragpanel
curl -v http://127.0.0.1:8080/healthz
```

- 服务没起来：看日志报错。常见是端口被占用（见下）或数据目录权限不对（`/var/lib/fragpanel` 属主应为 `fragpanel`）。
- 本机 `curl` 正常、外部打不开：防火墙或云安全组没放行面板端口 8080/tcp，见[部署指南的防火墙一节](deployment.md#防火墙端口)。
- 改过端口忘了：`systemctl cat fragpanel` 看 unit 里的 `FRAGPANEL_ADDR`。

## SteamCMD 退出码 127 / 提示缺少 32 位运行库

SteamCMD 在 Linux 上是 32 位程序，缺 32 位动态加载器 `/lib/ld-linux.so.2` 时会直接退出，面板会拒绝实例更新并在检查清单页提示。手动装：

```sh
# Debian / Ubuntu
sudo apt update && sudo apt install -y lib32gcc-s1 lib32stdc++6

# Fedora / RHEL
sudo dnf install -y glibc.i686 libstdc++.i686

# Arch（先在 /etc/pacman.conf 启用 [multilib]）
sudo pacman -Sy --noconfirm lib32-gcc-libs
```

装完不用重启面板，重新点更新即可。一键安装脚本本来会自动装这一步；如果当时装失败（比如 apt 源不可用），日志和检查清单页都会有提示，修好源之后按上面手动装或重跑安装脚本。

arm64 机器上 SteamCMD 和 CS2 是 x86 程序，光装 32 位库不够，需要系统有 x86 兼容层；没有的话建议换 amd64 机器跑实例。

## 磁盘空间不足 / No space left on device

CS2 服务端文件约 71 GB，更新时还要额外临时空间，实例所在分区建议至少 80 GB 空闲。检查：

```sh
df -h /var/lib/fragpanel
sudo du -sh /var/lib/fragpanel/*
```

注意实例目录建在哪，空间就吃在哪。如果根分区小、数据盘大，把实例目录建到大盘上，但要记得给服务加 `ReadWritePaths=` 放行并给 `fragpanel` 用户写权限，步骤见[部署指南](deployment.md#实例目录放在别处)。下载中断后重新点更新，SteamCMD 会校验已有文件（`app_update 730 validate`）并续上，不用从头下。

## 端口被占用

面板起不来且日志里有 `address already in use`，或实例启动后立刻退出：

```sh
sudo ss -tlnp | grep 8080     # 面板端口（TCP）
sudo ss -ulnp | grep 27015    # 游戏端口（UDP）
sudo ss -tlnp | grep 27015    # RCON（TCP）
```

- 面板端口被占：换端口重跑安装脚本（`FRAGPANEL_PORT=9090`），或停掉占用的程序。
- 游戏端口被占：常见是上一个实例没退干净，或两个实例填了同一个端口。每个实例必须用独立游戏端口，在实例配置里改掉冲突的那个。检查清单页的「游戏端口」项会报重复和占用情况。

## RCON 连接被拒绝 / 面板显示不了玩家数和地图

面板通过 `127.0.0.1:<游戏端口>` 的 TCP 连 RCON，显示玩家数、地图、发命令、优雅停服都靠它。连不上时按顺序查：

1. 实例真的在运行吗？看实例日志，CS2 进程退出的话 RCON 自然连不上。
2. 实例配置里填了 RCON 密码吗？没填面板就不会带 `-usercon` 和 `+rcon_password` 启动，RCON 不监听。检查清单页的「RCON 密码」项会提示。
3. 改过 RCON 密码后重启过实例吗？启动参数里的密码和 `game/csgo/cfg/server.cfg` 里的 `rcon_password` 要一致，改完必须重启实例才生效。
4. 服务器刚启动还在加载地图，等日志出现地图加载完成再试；刚启动的几十秒连不上是正常的。

外部工具连 RCON 还需要防火墙放行游戏端口的 TCP；只用面板的话不需要对公网开放。

## 玩家连不上服务器 / 服务器列表里找不到

- 先在本机或局域网用 CS2 控制台 `connect <服务器IP>:27015` 直连试。直连通、列表里没有，多半是没填 GSLT，或 GSLT 不是 App ID 730 的。在 https://steamcommunity.com/dev/managegameservers 申请后填进实例配置并重启。
- 直连也不通：查游戏端口 UDP 是否在主机防火墙和云安全组都放行了（只放行 TCP 不够，游戏流量走 UDP）。
- 服务器设了密码时玩家要用 `connect <IP>:27015; password <密码>`，或在 `server.cfg` 里确认 `sv_password` 是不是你以为的那个。

## 插件（MetaMod / CounterStrikeSharp）装了不加载

- 顺序不能反：先装 MetaMod，再装 CounterStrikeSharp。没装 MetaMod 时面板会直接拒绝装 CounterStrikeSharp。
- MetaMod 靠 `game/csgo/gameinfo.gi` 里的 `Game csgo/addons/metamod` 一行加载，面板安装时会自动写入。CS2 大更新可能覆盖 `gameinfo.gi`，更新后插件失效时先查这一行还在不在，不在就重装一次 MetaMod。
- 文件位置：MetaMod 在实例目录的 `game/csgo/addons/metamod/`，CounterStrikeSharp 在 `game/csgo/addons/counterstrikesharp/`（有 `api/` 子目录才算装完整），插件本体放在 `game/csgo/addons/counterstrikesharp/plugins/`，禁用的在同级 `disabled/`。
- 装完或启用/禁用插件后要重启实例，运行中不会热加载。
- 还不行就看实例日志里 MetaMod / CounterStrikeSharp 的报错；CS2 更新后插件框架经常要等上游发新版适配，面板里重装一次就是拉最新版。

## 忘了 admin 密码

分两种情况：

**从没改过初始密码**：它还写在安装时的环境文件里。

```sh
sudo cat /etc/fragpanel/fragpanel.env
```

里面的 `FRAGPANEL_PASSWORD` 就是初始密码（手动部署时看你自己设的环境变量；没设的话是首次启动时打印在日志里的随机密码）。

**改过又忘了**：面板没有找回功能，`FRAGPANEL_PASSWORD` 只在首次运行时播种，改环境变量不会覆盖已有账号。最后手段是重置用户文件——会删掉所有账号，然后用环境文件里的密码重新播种 `admin`：

```sh
sudo systemctl stop fragpanel
sudo cp /var/lib/fragpanel/users.json /var/lib/fragpanel/users.json.bak
sudo rm /var/lib/fragpanel/users.json
sudo systemctl start fragpanel
```

然后用 `/etc/fragpanel/fragpanel.env` 里的密码登录 `admin`，立刻改密码，并按需重建其他账号。实例配置在 `instances.json` 里，不受影响。

## SteamCMD 下载或 CS2 更新卡住、失败

- 面板托管的 SteamCMD 装在数据目录的 `steamcmd/` 下（`/var/lib/fragpanel/steamcmd/`）。下载失败先查服务器能不能访问外网（GitHub 和 Steam CDN），再在面板里重试。
- 更新输出里出现磁盘相关错误看上面「磁盘空间不足」；出现 127 看「32 位运行库」。
- 实例填了自定义 `steamcmdPath` 时面板用那个，不用托管版；路径写错就会更新失败，改回默认（留空或 `steamcmd`）即切回托管版。
- 更新中途断了直接再点一次更新，`validate` 会校验并补齐文件。

## 改了配置不生效

`server.cfg` 和启动参数大多在实例启动时读取，改完重启实例。面板设置页改的面板名、会话时长是即时生效的；改自己的密码后其他会话会被踢下线，当前会话保留。
