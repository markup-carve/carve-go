# carve-go

carve-go is a pure-Go module for Go applications that render [Carve](https://markup-carve.github.io/carve/) documents. It embeds the [carve-rs](https://github.com/markup-carve/carve-rs) engine and runs it with wazero.

## Install

Requires Go 1.25.0 or later. No Rust toolchain, cgo, or JavaScript host is needed to use the module.

```bash
go get github.com/markup-carve/carve-go@v0.2
```

## Usage

```go
package main

import (
	"fmt"

	carve "github.com/markup-carve/carve-go"
)

func main() {
	html, err := carve.ToHTML("# Hello")
	if err != nil {
		panic(err)
	}
	fmt.Print(html)
}
```

## Documentation

- [Carve documentation](https://markup-carve.github.io/carve/)
- [Go API reference](docs/reference.md)
- [Migration guide](docs/migration.md)
- [Development guide](docs/development.md)

## License

[MIT](LICENSE)
