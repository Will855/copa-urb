// Package main verifica que un hash argon2id almacenado corresponde a un
// valor dado. Es una herramienta de diagnostico para desarrollo.
//
// Uso: go run ./internal/tools/hashcheck <hash> <valor>
package main

import (
	"fmt"
	"os"

	"github.com/copaurb/futsalpro/backend/internal/usecase/auth"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "uso: hashcheck <hash> <valor>")
		os.Exit(2)
	}
	h := auth.NewArgon2Hasher()
	fmt.Println("verify_correct:", h.Verify(os.Args[1], os.Args[2]))
	fmt.Println("verify_wrong:  ", h.Verify(os.Args[1], "000000"))
}
