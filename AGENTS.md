# AGENTS.md

## Cursor Cloud specific instructions

This is a VS Code extension project (Container Tools / vscode-containers). It uses **Node.js 22.x** (pinned in `.nvmrc`) and **npm** as the package manager (`package-lock.json`).

### Quick reference

| Task | Command |
|---|---|
| Install deps | `npm install` |
| Lint | `npm run lint` |
| Type-check | `npm run build:check` |
| Build (esbuild + type-check) | `npm run build` |
| Run tests | `xvfb-run npm test` |
| Package VSIX | `npm run package` |
| Watch mode (esbuild) | `npm run build:esbuild -- --watch` |

### Testing caveats

- Tests use `@vscode/test-electron` which launches a real VS Code window. On headless Linux you **must** wrap the test command with `xvfb-run`: `xvfb-run npm test`.
- The D-Bus errors that appear in test output (`Failed to connect to the bus`) are harmless on headless systems and can be ignored.
- The test runner automatically downloads VS Code into `.vscode-test/` on first run; this directory is git-ignored.

### Build notes

- `npm run build` runs esbuild and TypeScript type-checking in parallel.
- The esbuild config (`esbuild.mjs`) bundles two language servers (Dockerfile and Compose) alongside the main extension entry point.
- The extension entry is `main.mjs`, with bundled output in `dist/`.

### Extension development

- To test the extension interactively, build it first (`npm run build`), then either:
  - Use the downloaded VS Code from `.vscode-test/` to install the VSIX: `.vscode-test/vscode-linux-x64-*/bin/code --install-extension *.vsix`
  - Or run `npm run package` to create a `.vsix`, then install it.
- The extension depends on Docker/Podman being available for container management features, but loads and registers its commands without a container runtime.
