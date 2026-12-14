// Command terraform-provider-prodantix serves the Prodantix provider to
// OpenTofu and Terraform.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/Bomdisoft/terraform-provider-prodantix/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var version = "dev"

func main() {
	debug := flag.Bool("debug", false, "serve with support for debuggers")
	flag.Parse()
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.opentofu.org/bomdisoft/prodantix",
		Debug:   *debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}
