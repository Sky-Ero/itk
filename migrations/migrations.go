package migrations

import (
	"embed"
	"io/fs"
)

//go:embed wallet/*.sql
var rawWalletFS embed.FS

var WalletFS fs.FS

func init() {
	var err error
	WalletFS, err = fs.Sub(rawWalletFS, "wallet")
	if err != nil {
		panic(err)
	}
}
