# bookbooru

A local, tag-first library and reader for EPUB, FB2, PDF and HTML books.

Fork of [monbooru](https://github.com/monbooru/monbooru) (AGPL-3.0), reworked for books: same single Go binary, one SQLite file per library, file watcher, tag engine, search and tag provenance. The image gallery is replaced by a book library and in-browser reader.

**Status:** early fork. The plan is in [DESIGN.md](DESIGN.md).

## Build

```sh
CGO_ENABLED=0 go build -o bookbooru.exe ./cmd/bookbooru
```

## Run

```sh
./bookbooru.exe -config ./bookbooru.toml
```

## License

AGPL-3.0, inherited from monbooru. See [LICENSE](LICENSE).
