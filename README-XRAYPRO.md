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

## Menú

1. Estado del servicio
2. Crear inbound (VMess/VLESS · XHTTP/WS/TCP)
3. Listar inbounds
4. Borrar inbound
5. Crear usuario UUID (generado o pegado) con días de vigencia
6. Listar usuarios y días restantes
7. Renovar usuario (sumar días)
8. Activar / deshabilitar usuario
9. Borrar usuario
10. Ver enlace de conexión (vmess:// o vless://)
11. Cambiar puerto de chequeo UUID
12. Reiniciar servicios
13. Respaldar datos
14. Restaurar respaldo
15. Actualizar núcleo Xray
16. Desinstalar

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
