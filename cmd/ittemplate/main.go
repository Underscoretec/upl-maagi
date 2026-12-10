// Command ittemplate starts ONE throwaway postgres container and builds the
// migrated integration-test template in it exactly once, then writes the
// container's host/port to an env file for `make test-integration` to source.
//
// This is the "Move 1" CI-speed step: instead of every integration package
// starting its own container and replaying the full ~450-migration Goose stack,
// the make target runs this once per suite run and points all packages at the
// shared container (MAAGI_IT_SHARED_HOST/PORT) via the testbed's shared mode.
//
// The container is deliberately NOT terminated when this process exits — it must
// outlive the builder for the test packages to connect. Run with
// TESTCONTAINERS_RYUK_DISABLED=true; the make target removes the container
// afterwards by the MAAGI_IT_SHARED_CONTAINER_ID written here.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	it "maagi/internal/shared/integration_tests"
)

func main() {
	out := flag.String("out", "", "path to write the MAAGI_IT_SHARED_* env file")
	flag.Parse()
	if *out == "" {
		fmt.Fprintln(os.Stderr, "ittemplate: -out <env-file> is required")
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	host, port, containerID, err := it.BuildSharedTemplate(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ittemplate: build shared template: %v\n", err)
		os.Exit(1)
	}

	content := fmt.Sprintf("MAAGI_IT_SHARED_HOST=%s\nMAAGI_IT_SHARED_PORT=%s\nMAAGI_IT_SHARED_CONTAINER_ID=%s\n", host, port, containerID)
	if err := os.WriteFile(*out, []byte(content), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "ittemplate: write env file %s: %v\n", *out, err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "ittemplate: shared template ready at %s:%s (env → %s)\n", host, port, *out)
}
