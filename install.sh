#!/bin/bash

# Copyright (C) 2025-2026 Mia McMahill
#
# This program is free software; you can redistribute it and/or modify
# it under the terms of the GNU General Public License as published by
# the Free Software Foundation; either version 2 of the License, or
# (at your option) any later version.
#
# This program is distributed in the hope that it will be useful,
# but WITHOUT ANY WARRANTY; without even the implied warranty of
# MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
# GNU General Public License for more details.

set -euo pipefail

script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" &> /dev/null && pwd)

updates="ask"

while (($#)); do
    case "$1" in
        --enable-updates)
            updates="enable"
            ;;
        --disable-updates)
            updates="disable"
            ;;
        -h|--help)
            printf 'Usage: %s [--enable-updates | --disable-updates]\n' "$0"
            exit 0
            ;;
        *)
            printf 'Unknown option: %s\n' "$1" >&2
            exit 1
            ;;
    esac
    shift
done

sudo install -m 0755 -o root -g root -d /etc/odamaster

if [[ ! -e /etc/odamaster/odamaster.json ]]; then
    sudo install -T -m 0644 -o root -g root "$script_dir/odamaster.example.json" /etc/odamaster/odamaster.json
fi

echo 'Installing executable...'
sudo install -T -m 0755 -o root -g root "$script_dir/odamaster" "/usr/local/bin/odamaster"

echo 'Installing systemd units...'
sudo install -T -m 0644 -o root -g root "$script_dir/systemd/odamaster.service"        "/etc/systemd/system/odamaster.service"
sudo install -T -m 0644 -o root -g root "$script_dir/systemd/odamaster-update.service" "/etc/systemd/system/odamaster-update.service"
sudo install -T -m 0644 -o root -g root "$script_dir/systemd/odamaster-update.timer"   "/etc/systemd/system/odamaster-update.timer"

echo 'Enabling Odamaster daemon...'
sudo systemctl daemon-reload
sudo systemctl enable --now odamaster.service

case "$updates" in
    enable)
        sudo systemctl enable --now odamaster-update.timer
        echo 'Automatic updates enabled.'
        ;;
    disable)
        sudo systemctl disable --now odamaster-update.timer
        echo 'Automatic updates disabled.'
        ;;
    ask)
        while true; do
            read -r -p 'Enable automatic updates? [Y/n] ' answer || answer=y
            answer=${answer,,}

            case "$answer" in
                y|yes|'')
                    sudo systemctl enable --now odamaster-update.timer
                    echo 'Automatic updates enabled.'
                    break
                    ;;
                n|no)
                    sudo systemctl disable --now odamaster-update.timer
                    echo 'Automatic updates disabled.'
                    break
                    ;;
                *)
                    echo 'Please answer yes or no.'
                    ;;
            esac
        done
        ;;
esac
