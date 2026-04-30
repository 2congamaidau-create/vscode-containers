# Agents

## Cursor Cloud specific instructions

This is a VS Code extension ("Container Tools") built with TypeScript and bundled via esbuild. See `CONTRIBUTING.md` for general contributor setup and `package.json` `"scripts"` for all available commands.

### Key commands

| Task | Command |
|---|---|
| Install deps | `npm install` |
| Lint | `npm run lint` |
| Type check | `npm run build:check` |
| Build (bundle + types) | `npm run build` |
| Test | `xvfb-run npm test` |
| Package .vsix | `npm run package` |

### Gotchas

- **Node version**: `.nvmrc` pins Node 22.18. Run `nvm use` (or `nvm install 22.18`) before any npm commands.
- **Tests require a display**: The test suite launches a VS Code Electron instance via `@vscode/test-electron`. In headless environments run `xvfb-run npm test`. D-Bus errors in the test output are harmless and can be ignored.
- **Build runs esbuild + tsc in parallel**: `npm run build` spawns both `build:esbuild` (bundling) and `build:check` (type checking with `--noEmit`) concurrently.
- **No Docker required for dev**: Docker/Podman is only needed to exercise the extension's runtime features. Lint, build, and tests all pass without a container runtime.
