// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/alibaba/open-code-review/internal/llm"
	"github.com/alibaba/open-code-review/internal/llm/pibridge"
	"github.com/spf13/cobra"
)

// piCatalogTimeout bounds one catalog request. A refresh talks to every
// provider's catalog endpoint, so it needs a deadline even when the caller's
// context has none.
const piCatalogTimeout = 30 * time.Second

// normalizePiProvider accepts a bare Pi provider id or a pi:<id> selection and
// returns the id Pi understands.
func normalizePiProvider(arg string) (string, error) {
	selection := arg
	if !strings.HasPrefix(selection, pibridge.ProviderPrefix) {
		selection = pibridge.ProviderPrefix + selection
	}
	id, _, err := pibridge.ProviderID(selection)
	return id, err
}

func listPiProviders(ctx context.Context) ([]pibridge.Provider, error) {
	response, err := pibridge.Call(ctx, pibridge.Request{Op: pibridge.OpProviders})
	if err != nil {
		return nil, err
	}
	providers := append([]pibridge.Provider(nil), response.Providers...)
	sort.Slice(providers, func(i, j int) bool { return providers[i].ID < providers[j].ID })
	return providers, nil
}

func listPiModels(ctx context.Context, provider string) ([]pibridge.Model, error) {
	ctx, cancel := context.WithTimeout(ctx, piCatalogTimeout)
	defer cancel()
	response, err := pibridge.Call(ctx, pibridge.Request{Op: pibridge.OpModels, Provider: provider})
	if err != nil {
		return nil, err
	}
	models := append([]pibridge.Model(nil), response.Models...)
	sortModels(models)
	return models, nil
}

func listPiCatalog(ctx context.Context) ([]pibridge.CatalogEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, piCatalogTimeout)
	defer cancel()
	response, err := pibridge.Call(ctx, pibridge.Request{Op: pibridge.OpCatalog})
	if err != nil {
		return nil, err
	}
	catalog := append([]pibridge.CatalogEntry(nil), response.Catalog...)
	for i := range catalog {
		if catalog[i].Models == nil {
			catalog[i].Models = []pibridge.Model{}
		}
		sortModels(catalog[i].Models)
	}
	sort.Slice(catalog, func(i, j int) bool { return catalog[i].Provider.ID < catalog[j].Provider.ID })
	return catalog, nil
}

func sortModels(models []pibridge.Model) {
	sort.Slice(models, func(i, j int) bool { return models[i].ID < models[j].ID })
}

// modelEffortLabel appends the levels Pi declares for a model, so the catalog
// output tells the user which values `--model-effort` can actually use.
func modelEffortLabel(model pibridge.Model) string {
	levels := llm.SupportedModelEfforts(model.ThinkingLevels)
	if len(levels) == 0 {
		return ""
	}
	return "  (effort: " + strings.Join(levels, ", ") + ")"
}

var piCmd = &cobra.Command{
	Use:   "pi",
	Short: "Manage the optional Pi model backend",
	Long: `Install the optional Pi model backend and manage its credentials.

Pi supplies every provider and model it ships, with API keys, subscription
OAuth, and ambient cloud credentials. Credentials live in Pi's own agent
directory (default ~/.pi/agent). Selecting a Pi provider is explicit:
  ocr config set provider pi:openai
  ocr config set model <model-id>

Install with Node.js >=22.19.0 and npm:
  ocr pi install`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var (
	piProvidersJSON bool
	piModelsJSON    bool
	piLoginAPIKey   bool
	piLoginNoBrowse bool
)

var piInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install the pinned Pi SDK used by Pi providers",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return pibridge.Install(cmd.Context(), cmd.OutOrStdout())
	},
}

var piProvidersCmd = &cobra.Command{
	Use:   "providers",
	Short: "List providers the installed Pi SDK exposes",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		providers, err := listPiProviders(cmd.Context())
		if err != nil {
			return err
		}
		if piProvidersJSON {
			if providers == nil {
				providers = []pibridge.Provider{}
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(providers)
		}
		if len(providers) == 0 {
			fmt.Fprintln(cmd.ErrOrStderr(), "The installed Pi SDK exposes no providers.")
			return nil
		}
		w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
		for _, provider := range providers {
			fmt.Fprintf(w, "%s\t%s\n", provider.ID, provider.Name)
		}
		return w.Flush()
	},
}

var piModelsCmd = &cobra.Command{
	Use:   "models [provider]",
	Short: "List chat models for one Pi provider, or every provider",
	Args:  maximumArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			catalog, err := listPiCatalog(cmd.Context())
			if err != nil {
				return err
			}
			if piModelsJSON {
				if catalog == nil {
					catalog = []pibridge.CatalogEntry{}
				}
				return json.NewEncoder(cmd.OutOrStdout()).Encode(catalog)
			}
			return printPiCatalog(cmd.OutOrStdout(), cmd.ErrOrStderr(), catalog)
		}
		id, err := normalizePiProvider(args[0])
		if err != nil {
			return err
		}
		models, err := listPiModels(cmd.Context(), id)
		if err != nil {
			return err
		}
		if piModelsJSON {
			if models == nil {
				models = []pibridge.Model{}
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(models)
		}
		if len(models) == 0 {
			_, err := fmt.Fprintf(cmd.ErrOrStderr(), "No chat models are available for provider %q. It may only offer non-chat models, or its catalog could not be refreshed.\n", id)
			return err
		}
		w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
		for _, model := range models {
			fmt.Fprintf(w, "%s\t%s\n", model.ID, model.Name+modelEffortLabel(model))
		}
		return w.Flush()
	},
}

// printPiCatalog renders the grouped catalog. Each provider header names the
// provider exactly, and an empty group says so rather than disappearing.
func printPiCatalog(out, errOut io.Writer, catalog []pibridge.CatalogEntry) error {
	if len(catalog) == 0 {
		_, err := fmt.Fprintln(errOut, "The installed Pi SDK exposes no providers.")
		return err
	}
	for i, entry := range catalog {
		if i > 0 {
			if _, err := fmt.Fprintln(out); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(out, "%s\t%s\n", entry.Provider.ID, entry.Provider.Name); err != nil {
			return err
		}
		if len(entry.Models) == 0 {
			if _, err := fmt.Fprintln(out, "  (no chat models)"); err != nil {
				return err
			}
		} else {
			w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			for _, model := range entry.Models {
				fmt.Fprintf(w, "  %s\t%s\n", model.ID, model.Name+modelEffortLabel(model))
			}
			if err := w.Flush(); err != nil {
				return err
			}
		}
		if entry.RefreshFailed {
			if _, err := fmt.Fprintln(out, "  catalog refresh failed; showing cached models"); err != nil {
				return err
			}
		}
	}
	return nil
}

var piLoginCmd = &cobra.Command{
	Use:   "login <provider>",
	Short: "Sign in to a Pi provider or save its API key",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _, err := pibridge.ProviderID(pibridge.ProviderPrefix + args[0])
		if err != nil {
			return err
		}
		authArgs := []string{"login", id}
		if piLoginAPIKey {
			authArgs = append(authArgs, "--api-key")
		}
		if piLoginNoBrowse {
			authArgs = append(authArgs, "--no-browser")
		}
		return pibridge.Auth(cmd.Context(), authArgs, cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr())
	},
}

var piLogoutCmd = &cobra.Command{
	Use:   "logout <provider>",
	Short: "Remove the stored Pi credential for a provider",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _, err := pibridge.ProviderID(pibridge.ProviderPrefix + args[0])
		if err != nil {
			return err
		}
		return pibridge.Auth(cmd.Context(), []string{"logout", id}, cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr())
	},
}

var piStatusCmd = &cobra.Command{
	Use:   "status <provider>",
	Short: "Report whether a provider's credentials are ready",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _, err := pibridge.ProviderID(pibridge.ProviderPrefix + args[0])
		if err != nil {
			return err
		}
		authArgs := []string{"check", "--provider", id, "--json", "--no-refresh"}
		return pibridge.Auth(cmd.Context(), authArgs, cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr())
	},
}

func init() {
	piProvidersCmd.Flags().BoolVar(&piProvidersJSON, "json", false, "Output provider data as JSON")
	piModelsCmd.Flags().BoolVar(&piModelsJSON, "json", false, "Output model data as JSON")
	piLoginCmd.Flags().BoolVar(&piLoginAPIKey, "api-key", false, "Save an API key instead of signing in with an account")
	piLoginCmd.Flags().BoolVar(&piLoginNoBrowse, "no-browser", false, "Do not open a browser; use another sign-in method, e.g. device code")
	piCmd.AddCommand(piInstallCmd)
	piCmd.AddCommand(piProvidersCmd)
	piCmd.AddCommand(piModelsCmd)
	piCmd.AddCommand(piLoginCmd)
	piCmd.AddCommand(piLogoutCmd)
	piCmd.AddCommand(piStatusCmd)
	rootCmd.AddCommand(piCmd)
}
