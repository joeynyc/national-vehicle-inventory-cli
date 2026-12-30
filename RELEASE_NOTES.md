This release fixes repeat syncs, offline searches, and lost data. Everyone on v1.0.0 should update.

## Fixed
- `sync` works more than once. In v1.0.0 every sync after the first failed. It now fetches only the cars updated since the last one.
- Offline searches respect your filters. They used to return every saved car.
- `--csv` writes real CSV when you save it to a file, with one column per detail such as `vehicle.make`.
- Running several commands at the same time no longer loses saved cars.
- `export` reads your saved cars and uses no API calls. It used to call the API.
- `vin` looks a car up when it is not saved yet. It used to print `null`.
- `auth logout` clears every saved key.

## New
- `doctor` shows how many API calls you have used this month and how many are left.
- Listings show as one car per line with price, miles, and dealer. `--agent` output has the same details in a short, flat form.
- `auth set-token -` reads your key from standard input, so it stays out of your shell history.
- Your key, saved cars, and cached responses can only be read by your own user account.

## Changed
- A search with `--zip` gives an error when it runs offline, because distance cannot be checked without the API.
- `--compact` and `--agent` return different listing fields than v1.0.0: `vin`, `year`, `make`, `model`, `price`, `miles`, `dealer`, and a few more. Check any script that reads them.
- When `sync` stops at its page limit, use `sync --full` with a higher `--max-pages` to get the rest.
- The `import`, `tail`, and `workflow` commands are gone. Use `sync` to save listings.
- AI apps can no longer save files through tools marked read-only.
- Once this version has opened your saved data, v1.0.0 cannot open it.

## Install
Download the archive for your computer below. Each one has both the command line tool and the MCP server. Unpack it, put both programs on your `PATH`, and check the download against `checksums.txt`.
