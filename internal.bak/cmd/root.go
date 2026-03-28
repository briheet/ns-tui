package cmd

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"

	"github.com/briheet/ns-tui/internal/styles"
	"github.com/briheet/ns-tui/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var (
	// You wanna profile, this turns yes
	Profile bool

	// File to save cpu profile
	CpuFile *os.File

	// File to save memory profileA
	MemFile *os.File

	// Base Theme
	Theme string
)

func Execute(ctx context.Context) int {
	rootCmd := &cobra.Command{
		Use:   "ns-tui",
		Short: "A terminal UI for searching NixOS packages and Home Manager options",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if !Profile {
				return nil
			}

			var err error
			CpuFile, err = os.Create("cpu.pprof")
			if err != nil {
				return fmt.Errorf("creating cpu.pprof: %w", err)
			}

			if err := pprof.StartCPUProfile(CpuFile); err != nil {
				CpuFile.Close()
				return fmt.Errorf("starting CPU profile: %w", err)
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if Theme != "" {
				styles.SetTheme(Theme)
			}

			baseModel := ui.NewModel()
			p := tea.NewProgram(baseModel, tea.WithAltScreen(), tea.WithContext(ctx))

			if _, err := p.Run(); err != nil {
				return fmt.Errorf("running program: %w", err)
			}

			return nil
		},
		PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
			if !Profile {
				return nil
			}

			pprof.StopCPUProfile()
			CpuFile.Close()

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

	rootCmd.PersistentFlags().StringVarP(&Theme, "theme", "t", "", "catppuccin theme (mocha, latte, frappe, macchiato)")
	rootCmd.PersistentFlags().BoolVarP(&Profile, "profile", "p", false, "write cpu.pprof and mem.pprof profiles")

	if err := rootCmd.Execute(); err != nil {
		return 1
	}

	return 0
}
