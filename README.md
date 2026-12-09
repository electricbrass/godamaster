# Godamaster
Master server for [Odamex](https://github.com/odamex/odamex)

## Installation
The latest release can be downloaded [here](../../releases/latest) for Linux. The releases 
are statically linked and can be run portably. The included `install.sh` sets it up as a
systemd service with optional automatic updates.

To configure where updates are fetched from, place an [`odamaster.json`](odamaster.example.json) next to the executable or in `/etc/odamaster`.

### Note
systemd unit files are not updated by `odamaster update`. Run `install.sh` from a new release to update them instead.
