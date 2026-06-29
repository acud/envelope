// Copyright 2026 The Swarm Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"os"

	"github.com/ethersphere/bee/v2/cmd/bee/cmd"
	"github.com/ethersphere/envelope/internal/envapi"
	"github.com/ethersphere/envelope/internal/envcmd"
)

func main() {
	c, err := cmd.NewCommand(
		cmd.WithExtraCommands(envcmd.All()...),
		cmd.WithCommandFlags("start", envapi.Flags),
		cmd.WithPostNodeStart(envapi.Start),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	if err := c.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
