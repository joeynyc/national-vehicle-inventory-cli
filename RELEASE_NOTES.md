This release fixes old prices shown as live, exports that could erase your saved cars, and four smaller problems. Everyone on v1.0.0 or v1.1.0 should update.

## Fixed
- `--data-source live` always asks Auto.dev. It could repeat an answer up to 5 minutes old.
- A repeated answer can no longer put an old price back in your saved cars.
- `export --output` and `--deliver file:` refuse to write over a database. Pointing them at your saved cars used to erase them.
- `export` puts each car on one line, and a failed export leaves your earlier file alone.
- `vin --data-source live` works when your saved data is damaged.
- `doctor` shows a warning when other people on the computer can read your key file. It used to say OK. This works on Mac and Linux. On Windows it cannot check, so it no longer reports a problem there.
- For developers: tests ignore your real API key. A failing test could print it.

## Updating from v1.0.0
v1.1.0 fixed repeat syncs, offline searches, and lost data, and it changed a few commands. Read the [v1.1.0 notes](https://github.com/joeynyc/national-vehicle-inventory-cli/releases/tag/v1.1.0) first. Once this version has opened your saved data, v1.0.0 cannot open it.

## Install
Download the archive for your computer below. Each one has both the command line tool and the MCP server. Unpack it, put both programs on your `PATH`, and check the download against `checksums.txt`.
