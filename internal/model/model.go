// This file contains things related to model.
// The base model contains a struct with default values which is built via a options sturct.

package model

import (
	"time"

	"github.com/briheet/ns-tui/internal/nixpkgs"

	"github.com/charmbracelet/bubbles/textinput"
)

// Base model struct
type Model struct {
	textInput             textinput.Model
	cursor                int
	scrollOffset          int
	loading               bool
	err                   error
	width                 int
	height                int
	lastQuery             string
	searchTimer           *time.Timer
	applicationMode       Mode // This signifies the current mode(insert, normal, ...)
	selectedPackage       Package
	apiClient             *api.Client
	selectedInstallMethod int // 0-3 for the 4 install methods
	spinner               spinner.Model
	toastMessage          string
	toastVisible          bool
	showHelp              bool
	selectedTab           int       // 0=Nixpkgs, 1=Home Manager, 2=Pacman
	tabQueries            [3]string // Saved search text per tab
	cache                 renderCache

	// Nixpkgs stuff
	packages []nixpkgs.Package

	// Home Manager state
	hmOptions         []models.HMOption // All loaded HM options
	hmSearchResults   []models.HMOption // Current HM search results
	hmLoaded          bool              // Whether HM options are loaded
	hmLoading         bool              // Whether HM fetch is in progress
	showHMPrompt      bool              // Show the fetch prompt modal
	hmPromptSelection int               // 0=Yes, 1=No
	hmCursor          int               // Cursor for HM results
	hmScrollOffset    int               // Scroll offset for HM results
	hmLastQuery       string            // Last HM search query
	hmErr             error             // HM-specific error
	// Home Manager detail state
	selectedHMOption      *models.HMOption       // Currently viewed HM option
	hmDetailHistory       []models.HmDetailEntry // Navigation stack for back-traversal
	hmRelatedOptions      []models.HMOption      // Sibling options for current selection
	hmRelatedCursor       int                    // Cursor in related options list
	hmRelatedScrollOffset int                    // Scroll offset for related options
}

// Build new model func
func NewModel(opts ...Option) *Model {

	// Base Options
	o := &options{}

	// Apply opts we've gotten
	for _, opt := range opts {
		opt.apply(o)
	}

	return &Model{}
}
