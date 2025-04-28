#!/bin/bash
set -e # Exit on error
# set -x # Print all

# This script builds a BusyBox root filesystem to play with chroot.
if [ "$EUID" -ne 0 ]; then
    echo "Please run as root"
    exit
fi

if [ ! -e /bin/busybox ]; then
    echo "Busybox not found in /bin"
    echo "Please install busybox first"
    echo "On Debian/Ubuntu: apt install busybox"
    exit
fi


if ldd /bin/busybox; then
    # Busybox used libraries
    LIBDEPS=$(ldd /bin/busybox | grep -oE '/\w+\S+')
else
    # Busybox appears to be compiled statically
    LIBDEPS=""
fi

# Create a BusyBox root filesystem
mkdir -p busyboxroot/bin busyboxroot/proc
cp /bin/busybox busyboxroot/bin

# Copy the libraries
for lib in $LIBDEPS; do
    libdir=busyboxroot/$(dirname $lib)
    mkdir -p $libdir
    cp $lib $libdir
done

# Create busybox symlinks to have access to all the busybox commands
chroot busyboxroot /bin/busybox --install -s /bin

echo "BusyBox root filesystem created in $(pwd)/busyboxroot"
echo "You can now chroot into it with:"
echo "chroot $(pwd)/busyboxroot /bin/sh"
