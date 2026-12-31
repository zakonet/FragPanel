# 真机部署检查清单

第一次在真实服务器上部署时，按顺序逐项勾。每一项都写了预期结果，对不上就先停在那一项查，常见问题见 [faq.md](faq.md)。

## 0. 预检（装之前）

- [ ] 系统是 Linux amd64（`uname -m` 输出 `x86_64`）。arm64 面板能跑，但 SteamCMD/CS2 需要 x86 兼容层，没有就别在这台上开实例。
- [ ] 有 root 或 sudo。
- [ ] 实例所在分区空闲至少 80 GB（`df -h`）。CS2 文件约 71 GB，更新还要临时空间。
- [ ] 内存至少 4 GB（`free -h`），多实例再加。
- [ ] 面板端口 8080、游戏端口 27015 没被占用（`ss -tlnp | grep -E '8080|27015'`、`ss -ulnp | grep 27015` 无输出）。
- [ ] 云服务器的话，安全组已放行 8080/tcp、27015/udp、27015/tcp。
- [ ] 已申请 GSLT（https://steamcommunity.com/dev/managegameservers，App ID 730），记在手边。没有也能先装，服务器只是不进浏览器列表。

## 1. 一键安装

- [ ] 运行：`curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo sh`
- [ ] 输出里 32 位运行库一步成功（或明确知道失败原因，准备手动装）。
- [ ] 输出末尾打印了访问地址、用户名 `admin` 和初始密码——**把初始密码存好**，它只在这时完整显示一次（也写在 `/etc/fragpanel/fragpanel.env`）。
- [ ] 健康检查通过：脚本提示面板已就绪；手动验一次 `curl http://127.0.0.1:8080/healthz` 返回含 `"status":"ok"` 的 JSON。
- [ ] `systemctl status fragpanel` 显示 `active (running)`，且已 `enabled`（开机自启）。

## 2. 首次登录

- [ ] 浏览器打开 `http://<服务器IP>:8080`，用 `admin` + 初始密码登录成功。
- [ ] 立刻在设置里改掉 admin 密码，退出重登验证新密码可用。
- [ ] 打开检查清单页：操作系统、32 位运行库、磁盘空间为正常；SteamCMD、实例、GSLT、RCON 此时是警告属正常；防火墙项一直是警告（面板检测不了安全组），手动确认过即可。

## 3. 安装 SteamCMD

- [ ] 在面板 SteamCMD 页面点一键安装，等它完成。
- [ ] 检查清单页 SteamCMD 项变为正常，路径指向数据目录下的 `steamcmd/`。
- [ ] 若报缺少 32 位运行库：按 [faq.md](faq.md#steamcmd-退出码-127--提示缺少-32-位运行库) 手动装库后重试，不用重装面板。

## 4. 创建实例

- [ ] 用快速创建向导建实例：目录建在 `/var/lib/fragpanel/` 下（如 `/var/lib/fragpanel/match-1`），游戏端口 27015，填 RCON 密码和 GSLT。
- [ ] 创建后检查清单页的实例、GSLT、RCON、游戏端口项变为正常。
- [ ] 在文件页确认 `game/csgo/cfg/server.cfg` 已生成，里面 `rcon_password` 和向导里填的一致。

## 5. 安装 CS2 服务端

- [ ] 对实例点更新/安装，日志实时滚动，SteamCMD 以 `app_update 730 validate` 下载。
- [ ] 耐心等下载完成（约 71 GB，看带宽可能要很久）；中途失败就再点一次更新，会校验续传。
- [ ] 完成后实例目录下出现 `game/` 目录；`df -h` 确认磁盘没被写满。

## 6. 启动并连接

- [ ] 点启动实例，日志出现地图加载（默认 `de_dust2`）且进程保持运行，实例状态为运行中。
- [ ] 面板上能看到当前地图和玩家数（说明 RCON 通了；刚启动等几十秒再看）。
- [ ] 用 CS2 客户端控制台 `connect <服务器IP>:27015` 能进服，能选边、能走动。
- [ ] 若进不去：先分清是 UDP 没放行（直连超时）还是 GSLT 问题（直连通但列表没有），见 [faq.md](faq.md#玩家连不上服务器--服务器列表里找不到)。

## 7. 命令助手 / RCON

- [ ] 在面板命令助手里发一条只读命令（如查状态），有正常回显。
- [ ] 发一条能观察到效果的命令（如换图或发公告类命令），在游戏里确认生效。
- [ ] 在 RCON 控制台手动发 `status`，返回里地图、玩家数和面板显示一致。

## 8. 安装一个插件

- [ ] 先一键安装 MetaMod，成功后再一键安装 CounterStrikeSharp（顺序反了面板会拒绝）。
- [ ] 重启实例，日志里能看到 MetaMod / CounterStrikeSharp 加载，无报错刷屏。
- [ ] 上传或启用一个插件，重启实例后在游戏里验证它生效。
- [ ] 禁用该插件并重启，确认它不再加载（验证启停路径也通）。

## 9. 持久性验证

- [ ] `sudo systemctl restart fragpanel` 后面板能登录，实例列表、用户、设置都还在。
- [ ] 重启面板后实例状态正确（面板重启会带停子进程，实例需要手动再启动——确认启动后一切正常）。
- [ ] 条件允许时整机重启一次：面板开机自启（`systemctl is-enabled fragpanel` 为 `enabled`），登录后手动启动实例能正常进服。
- [ ] 备份一次数据目录：`sudo tar -czf fragpanel-backup.tar.gz -C /var/lib fragpanel`，并记下备份位置。

## 10. 收尾

- [ ] 防火墙只放行需要的端口：面板 8080/tcp、每个实例游戏端口的 UDP（TCP 按是否要外部 RCON 决定）。
- [ ] 初始密码已改、备份已做、GSLT 已填，这三样都确认过再对外开服。
