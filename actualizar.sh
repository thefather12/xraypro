#!/usr/bin/env bash
# Actualiza XRAYPRO a la versión más nueva y abre el menú.
# Uso: bash actualizar.sh
set -u
cd /usr/local/bin || exit 1
A=raw.githubusercontent.com
B=thefather12/xraypro
U=https://$A/$B/main/xraypro.sh
echo "Descargando XRAYPRO..."
curl -Ls -o xraypro "$U" || { echo "Error de descarga."; exit 1; }
if ! bash -n xraypro 2>/dev/null; then
    echo "La descarga no llegó completa. Inténtalo otra vez."
    exit 1
fi
chmod +x xraypro
echo "Actualizado. Abriendo el menú..."
exec xraypro
