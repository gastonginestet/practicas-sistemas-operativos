#!/bin/sh
set -e


if [ $(id -u) -ne 0 ]; then
    echo Ejecutar con root
    echo "\t- sudo $0"
    echo "\t- su -c $0"
    exit 1
fi

echo "Instalando el servicio de practica5"
mkdir -p /opt/sistemasoperativos
mkdir -p /opt/sistemasoperativos/proc

systemctl disable insecure_service.service || true
systemctl kill insecure_service.service || true
pkill -9 insecure_service || true

cp insecure_service /opt/sistemasoperativos/insecure_service
cp insecure_service.service /etc/systemd/system/insecure_service.service
chmod 644 /etc/systemd/system/insecure_service.service

systemctl daemon-reload
systemctl enable insecure_service.service
systemctl start insecure_service.service
echo "Servicio instalado y arrancado"

echo "Para ver el estado del servicio:"
echo "\tsystemctl status insecure_service.service"
echo "Para ver los logs del servicio:"
echo "\tsystemctl status insecure_service.service -l"
echo "Para detener el servicio:"
echo "\tsystemctl stop insecure_service.service"
echo "Para reiniciar el servicio:"
echo "\tsystemctl restart insecure_service.service"
echo "Para desinstalar el servicio:"
echo "\tsystemctl stop insecure_service.service"
echo "\trm /etc/systemd/system/insecure_service.service"
echo "\trm /opt/sistemasoperativos/insecure_service"
echo "\tsystemctl daemon-reload"