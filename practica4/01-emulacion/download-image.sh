#!/bin/bash

IMAGE_URL="https://archivos.linti.unlp.edu.ar/index.php/s/HN0BlBiZdxywcJB/download"


wget $IMAGE_URL -O sunos414.qcow2.xz
unxz sunos414.qcow2.xz
