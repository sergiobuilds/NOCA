// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/NVIDIA/NOCA/internal/config"
	"github.com/NVIDIA/NOCA/internal/router"
)

func TestRouterTextOutputIsSorted(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("NOCA_CREDENTIAL_ROOT", "")
	cfg := router.Config{
		Listen: "127.0.0.1:8090",
		Providers: map[string]router.Provider{
			"zeta":  {Type: "openai", APIKeyEnv: "ZETA_KEY"},
			"alpha": {Type: "nvidia", APIKeyEnv: "ALPHA_KEY"},
		},
		Routes: map[string]router.Route{
			"zulu":  {Provider: "alpha", Model: "one", Capability: router.CapabilityChat, Timeout: 30},
			"bravo": {Provider: "zeta", Model: "two", Capability: router.CapabilityChat, Timeout: 30},
		},
	}
	if err := router.SaveConfig(config.RouterConfigPath(), cfg); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		command *cobra.Command
		want    []string
	}{
		{routerRouteListCmd, []string{"bravo", "zulu"}},
		{routerProviderListCmd, []string{"alpha", "zeta"}},
		{routerStatusCmd, []string{"bravo", "zulu", "alpha", "zeta"}},
	} {
		t.Run(tc.command.CommandPath(), func(t *testing.T) {
			var buf bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetOut(&buf)
			if err := tc.command.RunE(cmd, nil); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, line := range strings.Split(buf.String(), "\n") {
				fields := strings.Fields(line)
				if len(fields) > 0 && slices.Contains(tc.want, fields[0]) {
					got = append(got, fields[0])
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got rows %v, want %v", got, tc.want)
			}
		})
	}
}
