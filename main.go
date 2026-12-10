package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/onesignal/terraform-provider-spicedb/internal/provider"
)

// Set by goreleaser via ldflags at release time.
var (
	version = "dev"
	commit  = "" //nolint:unused
)

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run the provider with debugger support")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/onesignal/spicedb",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}
