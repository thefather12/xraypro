# TX-UI Turbo

Panel Xray (fork de TX-UI/x-ui) con **vencimiento de UUID** integrado para TURBO-VPN:

- Cada cliente tiene fecha de vencimiento (ExpiryTime) en el panel.
- Puerto **89**: `GET /?uuid=<uuid>` responde `{"found":true,"days":N}`.
  - N > 0: activo, días restantes. N = 0: vencido/deshabilitado/no existe.
  - Cliente sin fecha: 3650 días.
- Ruta espejo en el puerto del panel: `GET /turbo/uuid?uuid=<uuid>`.
- Ajuste `turboUuidPort` (defecto 89; 0 apaga el listener).

## Instalar en un VPS limpio (Ubuntu/Debian)

```bash
bash <(curl -Ls https://raw.githubusercontent.com/thefather12/xraypro/main/install.sh)
```

## Migrar desde el VPS anterior

1. En el VPS viejo: `cp /etc/x-ui/x-ui.db ~/x-ui.db.bak` y descarga ese archivo.
2. En el VPS nuevo, tras instalar: detén el servicio, copia la base y arranca:
   `systemctl stop x-ui && cp x-ui.db.bak /etc/x-ui/x-ui.db && systemctl start x-ui`
3. Apunta tu dominio (registro A) a la IP del VPS nuevo.
