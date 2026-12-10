package main

import (
	"bytes"
	"fmt"
	"os"

	"github.com/dmitriyb/spexmachina/render"
	"github.com/dmitriyb/spexmachina/schema"
	"github.com/spf13/cobra"
)

func newRenderCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "render",
		Short: "Render spec as markdown, DOT, or JSON",
		Long: `Render the spec directory in the specified format.

Output formats:
  markdown  Collated spec document (default)
  dot       Graphviz DOT graph
  json      Machine-readable JSON graph

With --format json, --slim reduces the graph to nodes only, each carrying just
{id, type, name, module}. Inlined content and descriptions are dropped and node
IDs are the bare identity hashes, which makes the output a compact name→hash
lookup table. Edges are omitted; read them from module.json.

Examples:
  spex render --format markdown
  spex render --format dot | dot -Tpng > spec.png
  spex render --format json | jq '.nodes[] | select(.type == "component")'
  spex render --format json --slim | jq -r '.nodes[] | "\(.name)\t\(.id)"'`,
		Args: cobra.NoArgs,
		RunE: runRenderE,
	}
	cmd.Flags().StringP("format", "f", "markdown", "output format: markdown, dot, json")
	cmd.Flags().Bool("slim", false, "json only: emit nodes only as {id, type, name, module}")
	return cmd
}

func runRenderE(cmd *cobra.Command, args []string) error {
	specDir, err := resolveSpecDir(cmd)
	if err != nil {
		return err
	}

	format, _ := cmd.Flags().GetString("format")
	slim, _ := cmd.Flags().GetBool("slim")

	switch format {
	case "markdown", "dot", "json":
		// valid
	case "":
		return fmt.Errorf("render: invalid format %q (valid: markdown, dot, json)", format)
	default:
		return fmt.Errorf("render: unknown format %q (valid: markdown, dot, json)", format)
	}

	if slim && format != "json" {
		return fmt.Errorf("render: --slim requires --format json (got %q)", format)
	}

	// The spec format version is checked before the spec is read: an
	// out-of-range spec_version, or a units file under a version that does
	// not admit one, is one message naming project.json.
	profile, err := schema.ResolveProfile(specDir)
	if err != nil {
		return fmt.Errorf("render: %w", err)
	}
	if err := schema.CheckSpecFormat(specDir, profile); err != nil {
		return fmt.Errorf("render: %w", err)
	}

	spec, err := render.ReadSpec(specDir)
	if err != nil {
		return err
	}

	// Render into a buffer and write once: a renderer that fails midway
	// leaves stdout empty rather than holding a partial document.
	var buf bytes.Buffer
	switch format {
	case "markdown":
		err = render.RenderMarkdown(spec, &buf)
	case "dot":
		err = render.RenderDOT(spec, &buf)
	case "json":
		if slim {
			err = render.RenderJSONSlim(spec, &buf)
		} else {
			err = render.RenderJSON(spec, &buf)
		}
	}
	if err != nil {
		return err
	}
	if _, err := buf.WriteTo(os.Stdout); err != nil {
		return fmt.Errorf("render: write stdout: %w", err)
	}
	return nil
}
