# XRAYPRO — Panel Xray 100% por terminal (sin navegador)

Script bash que instala y gestiona un servidor Xray completo
desde SSH, sin panel web: inbounds VMess/VLESS, usuarios UUID
con vencimiento y chequeo de UUID en el puerto 89 compatible
con TURBO-VPN (`GET /?uuid=` → `{"days":N}`).

## Instalación (Ubuntu 20.04+ / Debian 11+, como root)

```bash
bash <(curl -Ls https://raw.githubusercontent.com/thefather12/xraypro/main/xraypro.sh)
```

Después el menú se abre con el comando `xraypro`.

## Menú (v2)

- **Servicio**: estado, reiniciar, actualizar núcleo
- **Inbounds**: crear (VMess/VLESS · XHTTP/WS/TCP), listar, borrar
- **Usuarios UUID**: crear (UUID generado o pegado, días y
  **cantidad de GB**), listar con días y consumo, renovar,
  cambiar GB, activar/deshabilitar, borrar, ver enlace
  vmess:// o vless:// listo para pegar en el GEN (con QR)
- **Extras**: bot de Telegram, dominio del servidor,
  puerto de chequeo, respaldos, desinstalar

## Cuota de GB

Cada usuario puede tener una cantidad de GB (0 = ilimitado).
El consumo se acumula desde las estadísticas de Xray cada
5 minutos; al agotar su cuota, el usuario sale de la
configuración y deja de conectar hasta renovarlo.

## Bot de Telegram

Menú → Bot de Telegram: pega el token de @BotFather y tu
chat ID (@userinfobot). Comandos: `/estado`, `/usuarios`,
`/consumo`. Además avisa solo cuando un usuario vence o
agota sus GB.

## Cómo funciona

- Datos en `/etc/xraypro/users.json`; el script regenera
  `/usr/local/etc/xray/config.json` y reinicia Xray.
- Los usuarios vencidos quedan fuera de la config (revisión
  automática cada hora con un timer de systemd).
- El chequeo de vencimiento corre como servicio propio
  (`xraypro-check`, puerto 89 por defecto): responde
  `{"found":true,"days":N}`; sin fecha → 3650.
- Estadísticas de tráfico activadas (API de Xray en
  127.0.0.1:10085).

## TURBO-VPN

En el GEN, el campo **CheckUser V2Ray** apunta a
`tu-dominio:89` (o la IP del VPS). La app valida el UUID y
muestra los días restantes igual que con el panel TX-UI.
