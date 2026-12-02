#!/bin/bash
# 在 47.108.186.217 安装 forward-proxy 的二进制和 systemd 服务。
set -euo pipefail

install_dir=/www/software/psou/proxy
binary="$install_dir/forward_proxy"
env_file="$install_dir/proxy.env"

if [[ ! -x ./forward_proxy ]]; then
    echo "ERROR: 当前目录缺少 Linux 构建产物 forward_proxy" >&2
    exit 1
fi
if [[ ! -f "$env_file" ]]; then
    echo "ERROR: 缺少环境配置 $env_file" >&2
    exit 1
fi

install -d -o www -g www "$install_dir"
install -m 755 -o www -g www ./forward_proxy "$binary"

cat > /etc/systemd/system/psou-forward-proxy.service <<EOF
[Unit]
Description=PSou forward proxy (DPS egress pool)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=www
Group=www
WorkingDirectory=$install_dir
EnvironmentFile=$env_file
ExecStart=$binary
Restart=always
RestartSec=3
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable psou-forward-proxy.service
systemctl restart psou-forward-proxy.service
sleep 2
systemctl status psou-forward-proxy.service --no-pager | head -8
echo "===== 端口检查 ====="
ss -tlnp | grep 8090 || echo "PORT_DOWN"
