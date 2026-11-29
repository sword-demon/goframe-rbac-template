# Packages

Each package under `src/packages/<name>/` is a **deep module**: a lot of
behaviour behind a small interface. Its public surface is its **entry points**,
the files at the package root. Everything in a subfolder is private.

```
src/packages/
  example/
    index.ts        entry point (public)
    client.ts       optional second entry point
    lib/            implementation (private)
    tests/          co-located tests and fixtures (private)
```

Copy the `example/` package as a starting template, or delete it.

## Rules

**Entry points are the interface.** Code outside a package, whether app code or
another package, may import only that package's root files. Never deep-import
`lib/` or any other subfolder.

**Inside a package, imports are free.** A package's own files may import each
other without restriction, which keeps implementation details local.

**Tests go through the entry points.** Files under `<pkg>/tests/` may import any
package's entry points and their own `tests/` fixtures, but never any package's
internals, not even their own.

**No cycles.** Dependency cycles are errors across the package tree.

Layering rules (which package may depend on which) are a separate concern; add
them to the commented stub in `.dependency-cruiser.cjs`.

## Running the check

```bash
npm run lint:boundaries
```

It also runs as part of `npm run build` and `npm run check`.

## Avoid barrel files

Do not funnel a package's whole subtree through one giant `index.ts`. Expose
several small entry points (`index.ts`, `client.ts`, `server.ts`) instead, and
keep implementation in subfolders.
