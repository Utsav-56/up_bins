package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"wifi-manager/core"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/evertras/bubble-table/table"
)

const (
	colSSID     = "ssid"
	colPassword = "password"
	colSecurity = "security"
	colStatus   = "status"
)

type viewState int

const (
	tableView viewState = iota
	qrView
	searchView
	exportView
)

type Model struct {
	table       table.Model
	profiles    []core.WifiProfile
	currentSSID string
	state       viewState
	searchInput string
	qrCode      string
	message     string
	exportPath  string
	err         error

	// timer info
	loadDuration time.Duration
	isLoading    bool

	// progressive loading
	totalProfiles  int
	loadedProfiles int
	pendingSSIDs   []string
	loadStartTime  time.Time

	// Styles
	baseStyle    lipgloss.Style
	headerStyle  lipgloss.Style
	messageStyle lipgloss.Style
	qrStyle      lipgloss.Style
	helpStyle    lipgloss.Style
}

type profilesLoadedMsg []core.WifiProfile
type currentSSIDMsg string
type errorMsg error
type successMsg string
type loadStartMsg struct{}
type profilesLoadedWithTimingMsg struct {
	profiles []core.WifiProfile
	duration time.Duration
}
type profileProgressMsg struct {
	profile core.WifiProfile
	index   int
	total   int
}
type profilesListMsg []string

func InitialModel() Model {
	// Create table columns
	columns := []table.Column{
		table.NewColumn(colSSID, "SSID", 25),
		table.NewColumn(colPassword, "Password", 20),
		table.NewColumn(colSecurity, "Security", 15),
		table.NewColumn(colStatus, "Status", 10),
	}

	// Create table with styling
	t := table.New(columns).
		WithRows([]table.Row{}).
		HeaderStyle(lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Background(lipgloss.Color("63")).
			Bold(true)).
		HighlightStyle(lipgloss.NewStyle().
			Foreground(lipgloss.Color("229")).
			Background(lipgloss.Color("57")).
			Bold(true)).
		Focused(true)

	// Initialize styles
	baseStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(1, 2)

	headerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("205")).
		Background(lipgloss.Color("235")).
		Bold(true).
		Padding(0, 1).
		MarginBottom(1)

	messageStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("34")).
		Bold(true).
		MarginTop(1)

	qrStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(1).
		MarginTop(1)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	return Model{
		table:        t,
		profiles:     []core.WifiProfile{},
		state:        tableView,
		baseStyle:    baseStyle,
		headerStyle:  headerStyle,
		messageStyle: messageStyle,
		qrStyle:      qrStyle,
		helpStyle:    helpStyle,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		func() tea.Msg { return loadStartMsg{} },
		loadProfilesProgressively(),
		getCurrentSSID,
	)
}

func loadProfilesWithTiming() tea.Cmd {
	return func() tea.Msg {
		startTime := time.Now()
		profiles, err := core.GetAllProfiles()
		duration := time.Since(startTime)

		if err != nil {
			return errorMsg(err)
		}

		// Create a combined message with timing info
		return profilesLoadedWithTimingMsg{profiles: profiles, duration: duration}
	}
}

func loadProfilesProgressively() tea.Cmd {
	return tea.Batch(
		func() tea.Msg {
			// First get the list of SSIDs
			ssids, err := core.GetAllSSIDs()
			if err != nil {
				return errorMsg(err)
			}
			return profilesListMsg(ssids)
		},
	)
}

func loadSingleProfile(ssid string, index, total int) tea.Cmd {
	return func() tea.Msg {
		// Create profile with basic info first
		profile := core.WifiProfile{SSID: ssid}

		// Get password and security concurrently
		passwordChan := make(chan string, 1)
		securityChan := make(chan string, 1)

		go func() {
			if password, err := core.GetPasswordFor(ssid); err == nil {
				passwordChan <- password
			} else {
				passwordChan <- ""
			}
		}()

		go func() {
			if security, err := core.GetSecurityType(ssid); err == nil {
				securityChan <- security
			} else {
				securityChan <- ""
			}
		}()

		profile.Password = <-passwordChan
		profile.Security = <-securityChan

		return profileProgressMsg{
			profile: profile,
			index:   index,
			total:   total,
		}
	}
}

func getCurrentSSID() tea.Msg {
	ssid, err := core.GetCurrentSSID()
	if err != nil {
		return currentSSIDMsg("")
	}
	return currentSSIDMsg(ssid)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.state {
		case tableView:
			return m.handleTableKeys(msg)
		case qrView:
			return m.handleQRKeys(msg)
		case searchView:
			return m.handleSearchKeys(msg)
		case exportView:
			return m.handleExportKeys(msg)
		}

	case profilesLoadedMsg:
		m.profiles = []core.WifiProfile(msg)
		m.table = m.rebuildTable()
		m.message = fmt.Sprintf("Loaded %d Wi-Fi profiles", len(m.profiles))

	case profilesLoadedWithTimingMsg:
		m.profiles = msg.profiles
		m.loadDuration = msg.duration
		m.isLoading = false
		m.table = m.rebuildTable()
		speedIndicator := "🚀"
		if msg.duration.Seconds() > 15 {
			speedIndicator = "🐌"
		} else if msg.duration.Seconds() > 5 {
			speedIndicator = "⚡"
		}
		m.message = fmt.Sprintf("%s Loaded %d Wi-Fi profiles in %.2f seconds (optimized)",
			speedIndicator, len(m.profiles), msg.duration.Seconds())

	case loadStartMsg:
		m.isLoading = true
		m.loadStartTime = time.Now()
		m.profiles = []core.WifiProfile{}
		m.loadedProfiles = 0
		m.totalProfiles = 0
		m.message = "⏳ Loading Wi-Fi profiles..."

	case profilesListMsg:
		// Got the list of SSIDs, now start loading them progressively
		ssids := []string(msg)
		m.totalProfiles = len(ssids)
		m.pendingSSIDs = ssids
		m.profiles = make([]core.WifiProfile, len(ssids))

		// Initialize table with placeholder entries
		for i, ssid := range ssids {
			m.profiles[i] = core.WifiProfile{
				SSID:     ssid,
				Password: "Loading...",
				Security: "Loading...",
			}
		}
		m.table = m.rebuildTable()
		m.message = fmt.Sprintf("📝 Found %d profiles, loading details...", len(ssids))

		// Start loading profiles progressively
		var cmds []tea.Cmd
		for i, ssid := range ssids {
			cmds = append(cmds, loadSingleProfile(ssid, i, len(ssids)))
		}
		return m, tea.Batch(cmds...)

	case profileProgressMsg:
		// Update individual profile as it loads
		if msg.index < len(m.profiles) {
			m.profiles[msg.index] = msg.profile
			m.loadedProfiles++

			// Update table with new data
			m.table = m.rebuildTable()

			// Update progress message
			progress := float64(m.loadedProfiles) / float64(m.totalProfiles) * 100
			m.message = fmt.Sprintf("⚡ Loading profiles... %d/%d (%.0f%%) - %s complete",
				m.loadedProfiles, m.totalProfiles, progress, msg.profile.SSID)

			// If all profiles are loaded, show completion message
			if m.loadedProfiles >= m.totalProfiles {
				duration := time.Since(m.loadStartTime)
				m.isLoading = false
				m.loadDuration = duration
				speedIndicator := "🚀"
				if duration.Seconds() > 15 {
					speedIndicator = "🐌"
				} else if duration.Seconds() > 5 {
					speedIndicator = "⚡"
				}
				m.message = fmt.Sprintf("%s All %d profiles loaded in %.2f seconds (progressive)",
					speedIndicator, m.totalProfiles, duration.Seconds())
			}
		}

	case currentSSIDMsg:
		m.currentSSID = string(msg)

	case errorMsg:
		m.err = error(msg)
		m.message = fmt.Sprintf("Error: %v", m.err)

	case successMsg:
		m.message = string(msg)
		m.err = nil

	case tea.WindowSizeMsg:
		m.table = m.table.WithTargetWidth(msg.Width - 4)
	}

	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m Model) handleTableKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case ":":
		// Handle vim-like commands
		return m, nil

	case "s":
		m.state = searchView
		m.searchInput = ""
		return m, nil

	case "enter":
		// Show QR for selected profile
		if row := m.table.HighlightedRow(); row.Data != nil {
			ssid := fmt.Sprintf("%v", row.Data[colSSID])
			return m.showQRForSSID(ssid)
		}

	case "d":
		return m, nil
		//Deadly code to delete the profile
		// Delete selected profile
		if row := m.table.HighlightedRow(); row.Data != nil {
			ssid := fmt.Sprintf("%v", row.Data[colSSID])
			return m.deleteProfile(ssid)
		}

	case "c":
		// Connect to selected profile
		if row := m.table.HighlightedRow(); row.Data != nil {
			ssid := fmt.Sprintf("%v", row.Data[colSSID])
			return m.connectToProfile(ssid)
		}

	case "e":
		m.state = exportView
		m.exportPath = "wifi_info.json"
		return m, nil

	case "r":
		return m, tea.Batch(
			func() tea.Msg { return loadStartMsg{} },
			loadProfilesProgressively(),
			getCurrentSSID,
		)
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m Model) handleQRKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.state = tableView
		return m, nil
	}
	return m, nil
}

func (m Model) handleSearchKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.state = tableView
		m.table = m.filterTable(m.searchInput)
		return m, nil
	case "esc":
		m.state = tableView
		return m, nil
	case "backspace":
		if len(m.searchInput) > 0 {
			m.searchInput = m.searchInput[:len(m.searchInput)-1]
		}
	default:
		if len(msg.String()) == 1 {
			m.searchInput += msg.String()
		}
	}
	return m, nil
}

func (m Model) handleExportKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.state = tableView
		return m.exportProfiles()
	case "esc":
		m.state = tableView
		return m, nil
	case "backspace":
		if len(m.exportPath) > 0 {
			m.exportPath = m.exportPath[:len(m.exportPath)-1]
		}
	default:
		if len(msg.String()) == 1 {
			m.exportPath += msg.String()
		}
	}
	return m, nil
}

func (m Model) showQRForSSID(ssid string) (tea.Model, tea.Cmd) {
	for _, profile := range m.profiles {
		if profile.SSID == ssid {
			if qr, err := core.GenerateQR(&profile); err == nil {
				m.qrCode = qr
				m.state = qrView
				m.message = fmt.Sprintf("QR Code for %s", ssid)
			} else {
				m.message = fmt.Sprintf("Failed to generate QR: %v", err)
			}
			break
		}
	}
	return m, nil
}

func (m Model) deleteProfile(ssid string) (tea.Model, tea.Cmd) {
	if err := core.DeleteProfile(ssid); err != nil {
		m.message = fmt.Sprintf("Failed to delete %s: %v", ssid, err)
	} else {
		m.message = fmt.Sprintf("Successfully deleted %s", ssid)
		return m, tea.Batch(
			func() tea.Msg { return loadStartMsg{} },
			loadProfilesProgressively(),
			getCurrentSSID,
		)
	}
	return m, nil
}

func (m Model) connectToProfile(ssid string) (tea.Model, tea.Cmd) {
	if err := core.ConnectToNetwork(ssid); err != nil {
		m.message = fmt.Sprintf("Failed to connect to %s: %v", ssid, err)
	} else {
		m.message = fmt.Sprintf("Attempting to connect to %s...", ssid)
	}
	return m, nil
}

func (m Model) exportProfiles() (tea.Model, tea.Cmd) {
	data, err := json.MarshalIndent(m.profiles, "", "  ")
	if err != nil {
		m.message = fmt.Sprintf("Failed to marshal data: %v", err)
		return m, nil
	}

	if err := os.WriteFile(m.exportPath, data, 0644); err != nil {
		m.message = fmt.Sprintf("Failed to write file: %v", err)
	} else {
		m.message = fmt.Sprintf("Successfully exported to %s", m.exportPath)
	}
	return m, nil
}

func (m Model) rebuildTable() table.Model {
	rows := make([]table.Row, len(m.profiles))
	for i, profile := range m.profiles {
		status := ""
		if profile.SSID == m.currentSSID {
			status = "Connected"
		}

		password := profile.Password
		if password == "" {
			password = "[Empty]"
		}

		rows[i] = table.NewRow(table.RowData{
			colSSID:     profile.SSID,
			colPassword: password,
			colSecurity: profile.Security,
			colStatus:   status,
		})
	}
	return m.table.WithRows(rows)
}

func (m Model) filterTable(search string) table.Model {
	if search == "" {
		return m.rebuildTable()
	}

	var filteredProfiles []core.WifiProfile
	search = strings.ToLower(search)

	for _, profile := range m.profiles {
		if strings.Contains(strings.ToLower(profile.SSID), search) ||
			strings.Contains(strings.ToLower(profile.Security), search) {
			filteredProfiles = append(filteredProfiles, profile)
		}
	}

	rows := make([]table.Row, len(filteredProfiles))
	for i, profile := range filteredProfiles {
		status := ""
		if profile.SSID == m.currentSSID {
			status = "Connected"
		}

		password := profile.Password
		if password == "" {
			password = "[Empty]"
		}

		rows[i] = table.NewRow(table.RowData{
			colSSID:     profile.SSID,
			colPassword: password,
			colSecurity: profile.Security,
			colStatus:   status,
		})
	}
	return m.table.WithRows(rows)
}

func (m Model) View() string {
	switch m.state {
	case tableView:
		return m.renderTableView()
	case qrView:
		return m.renderQRView()
	case searchView:
		return m.renderSearchView()
	case exportView:
		return m.renderExportView()
	default:
		return m.renderTableView()
	}
}

func (m Model) renderTableView() string {
	header := m.headerStyle.Render("📡 Wi-Fi Password Manager")

	content := []string{header}

	// Show current SSID prominently at the top
	if m.currentSSID != "" {
		currentStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("46")).
			Background(lipgloss.Color("237")).
			Bold(true).
			Padding(0, 1).
			MarginTop(1).
			MarginBottom(1)

		currentSSIDBox := currentStyle.Render(fmt.Sprintf("🌐 Currently Connected: %s", m.currentSSID))
		content = append(content, currentSSIDBox)
	}

	// Add loading progress if available
	if m.isLoading && m.totalProfiles > 0 {
		progressBar := m.renderProgressBar()
		content = append(content, progressBar)
	}

	// Add the main table
	content = append(content, m.baseStyle.Render(m.table.View()))

	// Add status message
	if m.message != "" {
		messageText := m.message
		if m.isLoading {
			messageText = "⏳ " + messageText
		}
		content = append(content, m.messageStyle.Render(messageText))
	}

	// Add help text
	help := m.helpStyle.Render(
		"Controls: ↑/↓ navigate • Enter: QR code • s: search • d: delete • c: connect • e: export • r: refresh • q: quit",
	)
	content = append(content, help)

	return lipgloss.JoinVertical(lipgloss.Left, content...)
}

func (m Model) renderProgressBar() string {
	if m.totalProfiles == 0 {
		return ""
	}

	progress := float64(m.loadedProfiles) / float64(m.totalProfiles)
	barWidth := 50
	filledWidth := int(progress * float64(barWidth))

	filled := strings.Repeat("█", filledWidth)
	empty := strings.Repeat("░", barWidth-filledWidth)

	progressStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("39")).
		MarginTop(1)

	progressText := fmt.Sprintf("Progress: [%s%s] %d/%d (%.0f%%)",
		filled, empty, m.loadedProfiles, m.totalProfiles, progress*100)

	return progressStyle.Render(progressText)
}

func (m Model) renderQRView() string {
	header := m.headerStyle.Render(fmt.Sprintf("🔗 %s", m.message))
	qr := m.qrStyle.Render(m.qrCode)
	help := m.helpStyle.Render("Press ESC to return to table view • q: quit")

	return lipgloss.JoinVertical(lipgloss.Left, header, qr, help)
}

func (m Model) renderSearchView() string {
	header := m.headerStyle.Render("🔍 Search Wi-Fi Profiles")
	searchBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(0, 1).
		Render(fmt.Sprintf("Search: %s█", m.searchInput))

	help := m.helpStyle.Render("Type to search • Enter: apply filter • ESC: cancel")

	return lipgloss.JoinVertical(lipgloss.Left, header, searchBox, help)
}

func (m Model) renderExportView() string {
	header := m.headerStyle.Render("💾 Export Wi-Fi Profiles")
	pathBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(0, 1).
		Render(fmt.Sprintf("Export to: %s█", m.exportPath))

	help := m.helpStyle.Render("Type filename • Enter: export • ESC: cancel")

	return lipgloss.JoinVertical(lipgloss.Left, header, pathBox, help)
}
