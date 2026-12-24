# Only the pressure profile uses this worker, on node 42. The disk image is
# created in a private directory. mount chooses an unused autoclear loop device.
set -eu
sudo -n unshare --mount --propagation private -- /bin/sh -ec '
    set -eu
    umask 077
    base=$(mktemp -d /tmp/matrix-disk.XXXXXXXX)
    disk=$base/volume
    cleanup() {
        if mountpoint -q "$disk"; then
            if [ -n "$(find "$disk" -path "*/stage/*" -type f -print -quit)" ]; then
                echo "pending stage files, preserving $base/image" >&2
                exit 1
            fi
            umount "$disk" || exit 1
        fi
        rm -f -- "$base/image"
        rmdir "$disk" "$base"
    }
    mkdir "$disk"
    trap cleanup EXIT
    chmod 0711 "$base"
    truncate -s 256M "$base/image"
    mkfs.ext4 -q -m 0 -L matrix-fixture "$base/image"
    mount -t ext4 -o loop,nodev,nosuid,noexec "$base/image" "$disk"
    chown "$1:$2" "$disk"
    chmod 0700 "$disk"
    setpriv --reuid="$1" --regid="$2" --init-groups env HOME="$3" MATRIX_DISK="$disk" /usr/bin/python3 -I -u -c "$4"
' sh "$(id -u)" "$(id -g)" "$HOME" "$1"
