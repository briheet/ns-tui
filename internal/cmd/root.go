package cmd

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"

	"github.com/briheet/ns-tui/internal/model"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var (
	// You wanna profile, this turns yes
	profile bool

	// File to save cpu profile
	cpuFile *os.File

	// File to save memory profileA
	memFile *os.File

	// Base Theme
	theme string
)

func Execute(ctx context.Context) int {
	rootCmd := &cobra.Command{
		Use:   "ns-tui",
		Short: "A terminal UI for searching NixOS packages and Home Manager options",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if !profile {
				return nil
			}

			var err error
			cpuFile, err = os.Create("cpu.pprof")
			if err != nil {
				return fmt.Errorf("creating cpu.pprof: %w", err)
			}

			if err := pprof.StartCPUProfile(cpuFile); err != nil {
				cpuFile.Close()
				return fmt.Errorf("starting CPU profile: %w", err)
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {

			// Get base as options help
			model := model.NewModel(
				model.WithNewTheme(theme),
			)

			// Build a new program
			program := tea.NewProgram(model)

			if _, err := program.Run(); err != nil {
				return fmt.Errorf("error while running the program: %v", err)
			}

			return nil
		},
		PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
			if !profile {
				return nil
			}

			pprof.StopCPUProfile()
			cpuFile.Close()

			runtime.GC()

			MemFile, err := os.Create("mem.pprof")
			if err != nil {
				return fmt.Errorf("creating mem.pprof: %w", err)
			}
			defer MemFile.Close()

			if err := pprof.WriteHeapProfile(MemFile); err != nil {
				return fmt.Errorf("writing heap profile: %w", err)
			}

			return nil
		},
	}

	rootCmd.PersistentFlags().StringVarP(&theme, "theme", "t", "", "catppuccin theme (mocha, latte, frappe, macchiato)")
	rootCmd.PersistentFlags().BoolVarP(&profile, "profile", "p", false, "write cpu.pprof and mem.pprof profiles")

	if err := rootCmd.Execute(); err != nil {
		return 1
	}

	return 0
}
