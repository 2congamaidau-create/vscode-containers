# AGENTS.md

## Cursor Cloud specific instructions

This is a VS Code extension (Container Tools / vscode-containers). It is a single-package Node.js/TypeScript project — not a monorepo.

### Key commands

| Task | Command |
|------|---------|
| Install deps | `npm install` |
| Lint | `npm run lint` |
| Build | `npm run build` |
| Type-check only | `npm run build:check` |
| Bundle only | `npm run build:esbuild` |
| Run tests | `xvfb-run npm test` |
| Package VSIX | `npm run package` |

### Testing caveats

- Tests use `@vscode/test-electron` which launches a real VS Code (Electron) window. On headless environments, you **must** prefix the test command with `xvfb-run` (e.g. `xvfb-run npm test`). Running `npm test` without `xvfb-run` will fail on headless servers.
- The dbus errors in test output (`Failed to connect to the bus`) are benign — they come from Electron running without a full desktop session and do not affect test results.
- Tests require the extension to be built first (`npm run build`). The test harness loads the extension from the `dist/` directory.

### Build notes

- The build uses `esbuild` (not `tsc` emit). `tsc --noEmit` is used only for type checking; esbuild handles bundling.
- Both `build:esbuild` and `build:check` run in parallel via `npm run build`.

### Node.js version

The `.nvmrc` specifies Node.js 22.18. Any Node.js 22.x should work.
