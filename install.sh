#!/bin/bash
# TX-UI Turbo: panel Xray con vencimiento de UUID (puerto 89) para TURBO-VPN
set -e
REPO="https://github.com/thefather12/xraypro"
echo "== Instalando TX-UI Turbo =="
mkdir -p /usr/local/x-ui /etc/x-ui
cd /tmp
curl -L -o x-ui-turbo "$REPO/releases/latest/download/x-ui-turbo"
cp x-ui-turbo /usr/local/x-ui/x-ui
chmod +x /usr/local/x-ui/x-ui
cat > /etc/systemd/system/x-ui.service <<'SVC'
[Unit]
Description=TX-UI Turbo (Xray panel con vencimiento UUID)
After=network.target
[Service]
Type=simple
ExecStart=/usr/local/x-ui/x-ui
Restart=on-failure
RestartSec=5
[Install]
WantedBy=multi-user.target
SVC
systemctl daemon-reload
systemctl enable x-ui
systemctl restart x-ui
ufw allow 89/tcp 2>/dev/null || true
ufw allow 8787/tcp 2>/dev/null || true
sleep 3
echo "== Prueba puerto 89 =="
curl -s "http://127.0.0.1:89/?uuid=prueba" || true
echo
echo "== Listo. Panel en el puerto 8787 (o el que traiga tu base de datos) =="
