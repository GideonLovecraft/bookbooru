# Bookbooru project brief

Bookbooru is a **booru for books**. The media type is EPUB, FB2, PDF and HTML;
the product model is still a booru: tag, organize, search and browse a library.
The booru layer is the base of the project, not leftover monbooru code.

## Non-negotiables

- Tags are core: categories, aliases, implications, tag search, tag pages,
  tag rules/provenance and the tag sidebar are the organizing model.
- Global tags are core. They are local cross-library shared tag definitions,
  not a remote-service feature.
- The Booru-compatible API is a product surface for booru clients. It is not
  the core REST API, and it is not image-era bloat. Keep it.
- The plugin option stays.

## Audit and cleanup rules

- A feature inherited from monbooru is not bloat just because monbooru was
  image-first. Judge it by its current role in Bookbooru.
- “Book-only” does not mean “booru-feature-free”.
- A route or caller missing is a wiring question, not permission to delete the
  feature. Verify current intent before removing anything.
- Audits recommend cuts. They do not authorize product cuts. Do not remove
  tag, global-tag, tag-rule, tag-search or Booru-API functionality without
  explicit approval.
- AI taggers are a separate topic from tags. Tags stay regardless of whether
  AI taggers are enabled or removed.

## Product surfaces

- `/api/v1/*` is the core Bookbooru REST API.
- The Booru-compatible API is a separate read-only Danbooru-style surface for
  clients such as LoliSnatcher, Boorusama and Grabber.
- Tags and global tags are core features, not optional integrations.

## Release tooling memo

- Before downloading a build tool, check `D:\bookbooru\.tools` (drive D:,
  not just `Program Files`/C:). Prior releases already installed Inno Setup:
  use `D:\bookbooru\.tools\innosetup\ISCC.exe` directly with
  `packaging\windows\bookbooru.iss`. Do not download or reinstall it.
- Release binaries come from `VERSION.md`; build the Windows GUI intermediate
  as `dist/v<version>/bookbooru-windows.exe` so the installer's `[Files]`
  source exists, run the existing ISCC, then remove the intermediate.
  `go run ./packaging/build-deb` builds the Linux package from the Linux binary.

This brief wins over earlier fork and cleanup plans.

Full project definition, bases, example references and the working history are
in [`docs/project-brief.md`](docs/project-brief.md).
