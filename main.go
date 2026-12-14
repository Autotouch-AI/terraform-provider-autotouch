package main

import (
	"context"
	"flag"
	"log"

	"github.com/Autotouch-AI/terraform-provider-autotouch/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var (
	// version is set by GoReleaser via ldflags during release builds.
	version = "dev"
	// commit is set by GoReleaser via ldflags during release builds.
	commit = ""
)

func main() {
	var debug bool

	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/Autotouch-AI/autotouch",
		Debug:   debug,
	}

	if err := providerserver.Serve(context.Background(), provider.New(version), opts); err != nil {
		log.Fatal(err.Error())
	}
}
