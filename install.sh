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

sudo install -m 0755 -o root -g root -d /etc/odamaster

if [[ ! -e /etc/odamaster/odamaster.json ]]; then
    sudo install -T -m 0644 -o root -g root "$script_dir/odamaster.example.json" /etc/odamaster/odamaster.json
fi

sudo install -T -m 0755 -o root -g root "$script_dir/odamaster" "/usr/local/bin/odamaster"

sudo install -T -m 0644 -o root -g root "$script_dir/systemd/odamaster.service"        "/etc/systemd/system/odamaster.service"
sudo install -T -m 0644 -o root -g root "$script_dir/systemd/odamaster-update.service" "/etc/systemd/system/odamaster-update.service"
sudo install -T -m 0644 -o root -g root "$script_dir/systemd/odamaster-update.timer"   "/etc/systemd/system/odamaster-update.timer"

sudo systemctl daemon-reload
sudo systemctl enable --now odamaster-update.timer
sudo systemctl enable --now odamaster.service
