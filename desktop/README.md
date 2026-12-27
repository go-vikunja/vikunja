# Vikunja desktop

[![License: GPL-3.0-or-later](https://img.shields.io/badge/License-GPL--3.0--or--later-blue.svg)](LICENSE)

The Vikunja frontend all repackaged as an electron app to run as a desktop app!

## Dev

This package is only a thin wrapper around electron, so you need to build the frontend first:

```
cd frontend
pnpm install
cd ../desktop
pnpm install
pnpm build:frontend
```

`build:frontend` builds the frontend, copies it into `desktop/frontend` and moves its inline
`window.API_URL` script into its own file, which the app's Content Security Policy requires.

Then you can run the desktop app like this:

```
pnpm start
```

## Building for release

1. Run `pnpm build:frontend` as described above
2. Change the version in `package.json` (that's the one that will be used by electron-builder)
3. `pnpm install`
4. `pnpm run dist --linux --windows`

## License

This project is licensed under the GPL-3.0-or-later license. See the [LICENSE](LICENSE) file for details.
