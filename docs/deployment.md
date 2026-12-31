# 部署指南

FragPanel 是一个 Go 二进制，面板前端已内嵌，不需要数据库。推荐用一键安装脚本部署到 Linux 服务器上；手动部署、Docker、反向代理的说明在后面。

## 环境要求

- Linux x86_64（amd64）或 arm64。注意 SteamCMD 和 CS2 服务端是 x86 程序，arm64 机器需要系统层面的 x86 兼容能力才能跑它们，面板本身可以在 arm64 上运行。
- root 或 sudo 权限（安装脚本要装系统库、建系统用户、写 systemd unit）。
- 磁盘：CS2 服务端文件约 71 GB，加上更新时的临时空间，实例所在分区建议至少预留 80 GB 空闲。面板的检查清单页会在剩余空间低于 80 GB 时给出警告、低于 20 GB 时报错。
- 内存：面板本身占用很小；CS2 服务端建议至少 4 GB 内存，多实例按每个实例一份叠加。
- 网络：能访问 GitHub（下载 release 和插件）和 Steam CDN（下载 SteamCMD 与 CS2 服务端）。

## 一键安装

```sh
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo sh
```

装完后脚本会打印访问地址、用户名 `admin` 和初始密码，把密码记下来。浏览器打开 `http://<服务器IP>:8080` 即可登录。

可选参数通过环境变量传入：

```sh
# 换面板端口
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo FRAGPANEL_PORT=9090 sh

# 指定版本（不填装最新版）
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo FRAGPANEL_VERSION=v0.1.0 sh

# 自动添加防火墙规则（默认只打印需要开放的端口，不改防火墙）
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo FRAGPANEL_OPEN_FIREWALL=1 sh
```

### 安装脚本做了什么

按顺序执行，任何一步失败都会停下来并说明原因：

1. 检查系统是 Linux、架构是 amd64 或 arm64；不是 root 时尝试用 sudo 重新运行（通过管道运行时必须直接用 `sudo sh`）。
2. amd64 上安装 SteamCMD 需要的 32 位运行库：Debian/Ubuntu 装 `lib32gcc-s1`、`lib32stdc++6`（会先 `dpkg --add-architecture i386`），Fedora/RHEL 装 `glibc.i686`、`libstdc++.i686`，Arch 需要先在 `/etc/pacman.conf` 启用 multilib 再装 `lib32-gcc-libs`。这一步失败只警告，不中断安装，面板检查清单页会继续提示。
3. 从 GitHub Releases 下载对应架构的 `fragpanel-<版本>-linux-<架构>.tar.gz`，并用同 release 的 `checksums.txt` 校验 SHA-256（系统没有 `sha256sum` 时跳过校验并警告）。
4. 把二进制安装到 `/usr/local/bin/fragpanel`。
5. 创建系统用户 `fragpanel`（无登录 shell），创建数据目录 `/var/lib/fragpanel`（属主 `fragpanel`，权限 0750）和配置目录 `/etc/fragpanel`。
6. 首次安装时生成 24 位随机初始密码，写入 `/etc/fragpanel/fragpanel.env`（权限 600），并在安装结束时打印一次。已有该文件时沿用、不覆盖、不显示。
7. 写入 systemd unit `/etc/systemd/system/fragpanel.service`，`systemctl daemon-reload` 后启用并启动服务（服务已在运行时改为重启）。
8. 等待最多 30 秒，轮询 `http://127.0.0.1:<端口>/healthz` 确认面板就绪；超时会警告并给出看日志的命令。
9. 打印需要开放的防火墙端口；设了 `FRAGPANEL_OPEN_FIREWALL=1` 时自动添加 ufw 或 firewalld 规则。

没有可用 systemd 时，脚本会打印手动启动命令，面板不会自动拉起。

## 安装后的文件布局

| 路径 | 用途 |
| --- | --- |
| `/usr/local/bin/fragpanel` | 面板二进制 |
| `/var/lib/fragpanel/` | 数据目录（`FRAGPANEL_DATA`）：`users.json`、`instances.json`、设置、面板托管的 SteamCMD（`steamcmd/`） |
| `/etc/fragpanel/fragpanel.env` | 初始密码等环境变量，权限 600 |
| `/etc/systemd/system/fragpanel.service` | systemd unit |

实例目录建议建在 `/var/lib/fragpanel/` 下面。unit 里开了 `ProtectSystem=strict`，数据目录之外的路径对面板进程只读；实例放在别处时，要给服务加 `ReadWritePaths=` 放行（见下面「实例目录放在别处」）。

## 服务管理

```sh
sudo systemctl status fragpanel     # 看状态
sudo systemctl restart fragpanel    # 重启
sudo systemctl stop fragpanel       # 停止（游戏实例是面板的子进程，会随之停止）
sudo journalctl -u fragpanel -f     # 跟踪日志
sudo journalctl -u fragpanel -n 100 --no-pager   # 最近 100 行
curl http://127.0.0.1:8080/healthz  # 健康检查，正常返回 {"status":"ok",...}
```

改面板端口：编辑 unit 里的 `Environment=FRAGPANEL_ADDR=:8080`，或者直接重跑安装脚本并带上 `FRAGPANEL_PORT`（已有密码文件会沿用）。改完 `sudo systemctl daemon-reload && sudo systemctl restart fragpanel`，并同步调整防火墙。

### 实例目录放在别处

比如实例想放在 `/srv/cs2`，先建目录并给 `fragpanel` 用户写权限，再加 drop-in：

```sh
sudo install -d -o fragpanel -g fragpanel /srv/cs2
sudo systemctl edit fragpanel
```

在编辑器里写入：

```ini
[Service]
ReadWritePaths=/srv/cs2
```

保存后 `sudo systemctl restart fragpanel`。

## 防火墙端口

需要开放的端口只有两类：

| 端口 | 协议 | 用途 |
| --- | --- | --- |
| 8080（或你改的面板端口） | TCP | FragPanel 面板 |
| 27015（每个实例的游戏端口） | UDP + TCP | CS2 游戏流量走 UDP；RCON 走同一端口的 TCP |

每个实例用独立的游戏端口，第二个实例比如 27016，就再放行 27016 的 UDP 和 TCP。面板自己通过 `127.0.0.1:<游戏端口>` 连 RCON，所以 RCON 不需要额外端口；但游戏端口的 TCP 要对玩家开放还是只对本机，取决于你是否要让外部工具连 RCON——只用面板的话可以只放行 UDP，玩家照常进服。

UFW：

```sh
sudo ufw allow 8080/tcp
sudo ufw allow 27015/udp
sudo ufw allow 27015/tcp
```

firewalld：

```sh
sudo firewall-cmd --permanent --add-port=8080/tcp
sudo firewall-cmd --permanent --add-port=27015/udp
sudo firewall-cmd --permanent --add-port=27015/tcp
sudo firewall-cmd --reload
```

云服务器还要在云厂商安全组里放行同样的端口，主机防火墙放行了不等于安全组放行了。面板无法自动检测这两处，检查清单页的防火墙项因此一直是警告状态，这是正常的。

## 升级

重跑一键安装命令即可，脚本会下载最新 release、替换二进制并重启服务，数据目录和密码文件不动：

```sh
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo sh
```

指定版本升级或回退用 `FRAGPANEL_VERSION=vX.Y.Z`。升级前建议备份数据目录：

```sh
sudo tar -czf fragpanel-backup.tar.gz -C /var/lib fragpanel
```

## 卸载

```sh
sudo systemctl disable --now fragpanel
sudo rm /etc/systemd/system/fragpanel.service
sudo systemctl daemon-reload
sudo rm /usr/local/bin/fragpanel
sudo rm -rf /etc/fragpanel
```

数据目录 `/var/lib/fragpanel` 里有用户、实例配置和（如果实例建在里面）CS2 服务端文件，确认不要了再删：

```sh
sudo rm -rf /var/lib/fragpanel
sudo userdel fragpanel
```

## 反向代理（可选）

面板是普通 HTTP 服务，可以放在 Nginx / Caddy 后面，用域名和 HTTPS 访问。注意日志流是 SSE 长连接，代理要关掉缓冲。Nginx 示例：

```nginx
server {
    listen 443 ssl;
    server_name panel.example.com;

    # ssl_certificate / ssl_certificate_key 按你的证书配置

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_buffering off;
        proxy_read_timeout 1h;
    }
}
```

走反向代理后，防火墙只需要对公网开放 443，面板端口 8080 可以只监听本机或只在防火墙里放行本机。游戏端口 27015 的 UDP/TCP 不经过反向代理，仍需直接放行。

## 手动部署与 Docker

不想用安装脚本时，可以从 [GitHub Releases](https://github.com/zakonet/FragPanel/releases) 下载对应平台的归档，解压后直接运行 `fragpanel`，用环境变量配置：`FRAGPANEL_ADDR`（默认 `:8080`）、`FRAGPANEL_DATA`（默认 `./data`）、`FRAGPANEL_PASSWORD`（仅首次运行播种 admin 密码，不填则随机生成并打印一次）。Linux 归档里附带 `deploy/fragpanel.service`，手动装 systemd 的步骤见 README 的 Deployment 一节。

Docker 镜像只含面板，不含 SteamCMD、CS2 和 32 位运行库，容器内的一键 SteamCMD 会因为缺 32 位加载器被拒绝；要在容器里跑 CS2 需要自己扩展镜像。细节同样见 README。

## 第一次登录之后

1. 用 `admin` 和初始密码登录，立刻在设置里改掉密码。
2. 打开检查清单页，逐项确认：32 位运行库、SteamCMD、磁盘空间、GSLT、RCON 密码、端口、防火墙。
3. 在 SteamCMD 页面一键安装 SteamCMD（装到数据目录的 `steamcmd/` 下，不用预先在主机上装）。
4. 用快速创建向导建第一个实例：填实例目录（建议在 `/var/lib/fragpanel/` 下）、游戏端口、RCON 密码、GSLT，向导会生成 `server.cfg` 和启动参数。
5. 对实例点更新/安装，等 SteamCMD 把 CS2（app 730）下载完，再启动实例。

GSLT（Game Server Login Token）在 https://steamcommunity.com/dev/managegameservers 申请，App ID 填 730；没填 GSLT 的服务器不会出现在服务器浏览器列表里，只能用 IP 直连。
