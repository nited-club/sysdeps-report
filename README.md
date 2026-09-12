# sysdeps-report

Walks an ELF binary tree, reads the DT_NEEDED entries of each file, and reports
which shared objects cannot be found in the supplied library directories.

```sh
go run . --missing-only --lib-dir /usr/lib --lib-dir /lib bin/ dist/
```

`--json` prints the same report as an array. `--catalog URL` fetches a
`{"sonames": {"libssl.so.3": "libssl3"}}` document and attaches package names to
missing entries. Exit code 2 means the arguments were rejected.

Tests: `go test ./...`.
