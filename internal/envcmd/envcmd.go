// Copyright 2026 The Swarm Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package envcmd holds the envelope's own CLI subcommands.
package envcmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// All returns the envelope-specific top-level commands to mount onto bee.
func All() []*cobra.Command {
	return []*cobra.Command{
		{
			Use:   "envelope-info",
			Short: "Print envelope embedding information",
			RunE: func(cmd *cobra.Command, args []string) error {
				_, err := fmt.Fprintln(cmd.OutOrStdout(),
					"envelope: bee is embedded in-process as a Go module")
				return err
			},
		},
	}
}
