package main

import "github.com/daffahilmyf/split-bill-go/cmd/splitbill/commands"

// @title Splitbill API
// @version 1.0
// @description Splitbill API
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter the token with the `Bearer` prefix, e.g. `Bearer <token>`
func main() {
	commands.Execute()
}
