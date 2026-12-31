# The coach program for one platform

This package holds the `coach` program for one operating system and CPU, which the end of its name gives. You don't need to install it yourself. Install [`@lousy-agents/coach`](https://www.npmjs.com/package/@lousy-agents/coach), and npm adds the package that fits your machine:

```sh
npm install -g @lousy-agents/coach
```

Coach reports structural risk in Go and TypeScript code before a person reads the diff. You, or your coding agent, run it in a Git repository on your own machine.

If `coach` says that this package is not installed, the install left out optional packages, or `node_modules` came from another operating system or CPU. Delete `node_modules` and install again, without `--omit=optional` or `--no-optional`. If the message stays, run `npm install -D @lousy-agents/coach` in the project. Keep the lockfile, because deleting it can change your other packages. [When an npm install fails](https://github.com/lousy-agents/coach/blob/main/docs/cli-codesignal.md#when-an-npm-install-fails) covers other causes.
