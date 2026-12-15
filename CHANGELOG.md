## Beta 0.32.0, Dec. 2026

- Gitpull return error by regrouping stderr and stdout
- Use lib4u/fake-useragent on download/https
- Remove the download timeout
- Downloads on github.com search the version files before download

## BETA, 0.28.0

- Nov.2026: ZIP archive can manage Symlink, remove old and recreate them
- Nov.2026: Add a new field strip_comp in YAML file
- Nov.2026: Add test on pkg/extract/tarxz_test.go
- Nov.2026: Add a Makefile
- Nov.2026: Move zip under pkg/extract with unzip_test.go
- Nov.2026: Add test on pkg/collection/cache
- Nov.2026: Add test on pkg/collection/yaml
- Nov.2026: Enhance startup time and performance.

## ALPHA, 0.14.0 - Nov.13 2026

- Nov.2026: [aa27444](https://github.com/szorfein/ryvst/commit/aa27444f513a313ee7c5bdaaa084cab4cd1c71c4) - Can download and copy svg icons
- Nov.2026: Can decompress tar.xz archive (LZMA2)
- Nov.2026: [0aebef9](https://github.com/szorfein/ryvst/commit/0aebef93d971f59716804085b04b7784d616e609) - Detect mimetype directly from an URL
- Nov.2026: [86626c5](https://github.com/szorfein/ryvst/commit/86626c55749ec9edad690ec9b40d464d83bcb3b2) - Can Decompress tar.gz
- Nov.2026: [0899777](https://github.com/szorfein/ryvst/commit/0899777b6b050ed0ced6d0a8a002e29a53d38926) - Support Git (only Clone and Pull), URL should end with suffix `.git`
- Nov.2026: [f2db758](https://github.com/szorfein/ryvst/commit/f2db758d01fc73fd72b5329c2dd95bd6ec04a746) - Download all the files one time with Goroutine
- Nov.2026: [445bab1](https://github.com/szorfein/ryvst/commit/445bab16e906804ce7ade2099d1ef0a585b2b9f3) - Can decompress ZIP archive file
- Add examples at [/examples](https://github.com/szorfein/ryvst/tree/main/examples), can be copied under `$HOME/.config/ryvst/`
- Better README
- [8ad3ff0](https://github.com/szorfein/ryvst/commit/8ad3ff06a984a23a7ad0b1c3fad1be9deef71d9a), Colorize Stdout
- Parse Time
- [5b862d6](https://github.com/szorfein/ryvst/commit/5b862d670ee4e14d82a92796aa5b6000cb24a99d), Downloads files with http.Get()
- Read collections in YAML
- Github workflow using [GoReleaser](https://goreleaser.com)
