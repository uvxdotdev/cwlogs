package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("205")).
			Background(lipgloss.Color("235")).
			Padding(0, 1).
			Bold(true)

	searchStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(1, 2).
			Width(50)

	disabledSearchStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("240")).
				Foreground(lipgloss.Color("240")).
				Padding(1, 2).
				Width(50)

	buttonStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("230")).
			Padding(0, 2).
			Margin(0, 1)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Margin(1, 0)

	logGroupStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("36")).
			Margin(0, 2)

	highlightStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("205")).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("46")).
			Bold(true)

	logGroupBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("62")).
				Padding(1, 2).
				Height(12).
				Width(80)

	pinnedBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")).
			Padding(1, 2).
			Height(7).
			Width(80)

	pinnedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("205")).
			Bold(true)

	tabStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("230")).
			Padding(0, 2).
			Margin(0, 1)

	activeTabStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("205")).
			Foreground(lipgloss.Color("235")).
			Padding(0, 2).
			Margin(0, 1).
			Bold(true)

	pinnedTabBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("205")).
				Padding(0, 1).
				Margin(0, 1).
				Height(1)

	activePinnedTabBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("46")).
				Padding(0, 1).
				Margin(0, 1).
				Height(1).
				Background(lipgloss.Color("22"))

	logStreamBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("36")).
				Padding(1, 2)
)

type model struct {
	searchInput        textinput.Model
	logGroups          []string
	filteredGroups     []string
	pinnedGroups       []string
	logStreams         map[string][]string
	loading            bool
	loadingStreams     bool
	spinner            spinner.Model
	err                error
	cacheDir           string
	client             *cloudwatchlogs.Client
	ready              bool
	selectedIndex      int
	scrollOffset       int
	statusMsg          string
	currentTab         int // 0 = log groups, 1 = log streams, 2 = log tailing (deprecated)
	selectedPinnedTab  int // 0-4 for pinned groups
	streamSelectedIdx  int
	streamScrollOffset int
	// Log tailing state
	tailingGroups map[string]*TailState
	// Tailing mode for streams tab - per pinned group
	streamTailingModes map[int]bool   // Track tailing mode per pinned group index
	currentTailKeys    map[int]string // Track tail key per pinned group index
	// Terminal dimensions
	terminalWidth  int
	terminalHeight int
}

type logGroupsMsg struct {
	groups []string
	err    error
}

type logStreamsMsg struct {
	logGroup string
	streams  []string
	err      error
}

type TailState struct {
	LogGroup   string
	LogStream  string
	Logs       []string
	IsActive   bool
	LastToken  string
	ScrollPos  int
	AutoScroll bool
	Cancel     context.CancelFunc
}

type logEventMsg struct {
	logGroup  string
	logStream string
	events    []string
	nextToken string
	err       error
}

type keyMap struct {
	Quit     key.Binding
	Refresh  key.Binding
	Enter    key.Binding
	PageUp   key.Binding
	PageDown key.Binding
	Home     key.Binding
	End      key.Binding
	Pin      key.Binding
	Tab      key.Binding
	Number1  key.Binding
	Number2  key.Binding
	Number3  key.Binding
	Number4  key.Binding
	Number5  key.Binding
	Escape   key.Binding
}

var keys = keyMap{
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("ctrl+c/q", "quit"),
	),
	Refresh: key.NewBinding(
		key.WithKeys("ctrl+r"),
		key.WithHelp("ctrl+r", "refresh log groups"),
	),
	PageUp: key.NewBinding(
		key.WithKeys("pgup"),
		key.WithHelp("pgup", "page up"),
	),
	PageDown: key.NewBinding(
		key.WithKeys("pgdown"),
		key.WithHelp("pgdown", "page down"),
	),
	Home: key.NewBinding(
		key.WithKeys("home"),
		key.WithHelp("home", "go to top"),
	),
	End: key.NewBinding(
		key.WithKeys("end"),
		key.WithHelp("end", "go to bottom"),
	),
	Pin: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "pin/unpin log group"),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "switch tabs"),
	),
	Number1: key.NewBinding(
		key.WithKeys("1"),
		key.WithHelp("1", "select pinned group 1"),
	),
	Number2: key.NewBinding(
		key.WithKeys("2"),
		key.WithHelp("2", "select pinned group 2"),
	),
	Number3: key.NewBinding(
		key.WithKeys("3"),
		key.WithHelp("3", "select pinned group 3"),
	),
	Number4: key.NewBinding(
		key.WithKeys("4"),
		key.WithHelp("4", "select pinned group 4"),
	),
	Number5: key.NewBinding(
		key.WithKeys("5"),
		key.WithHelp("5", "select pinned group 5"),
	),
	Escape: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "go back"),
	),
}

func initialModel() model {
	homeDir, _ := os.UserHomeDir()
	cacheDir := filepath.Join(homeDir, ".cwlogs")

	// Create cache directory if it doesn't exist
	os.MkdirAll(cacheDir, 0755)

	// Initialize text input
	ti := textinput.New()
	ti.Placeholder = "Search log groups..."
	ti.CharLimit = 50
	ti.Width = 46

	// Initialize spinner
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	m := model{
		searchInput:        ti,
		spinner:            s,
		cacheDir:           cacheDir,
		loading:            true,
		logStreams:         make(map[string][]string),
		currentTab:         0,
		selectedPinnedTab:  0,
		tailingGroups:      make(map[string]*TailState),
		streamTailingModes: make(map[int]bool),
		currentTailKeys:    make(map[int]string),
		terminalWidth:      120, // Default width for most modern terminals
		terminalHeight:     30,  // Default height for most modern terminals
	}

	// Load pinned groups
	m.loadPinnedGroups()

	return m
}

func (m *model) loadPinnedGroups() {
	pinnedFile := filepath.Join(m.cacheDir, "pinned_groups.json")
	if data, err := os.ReadFile(pinnedFile); err == nil {
		json.Unmarshal(data, &m.pinnedGroups)
	}
}

func (m *model) savePinnedGroups() {
	pinnedFile := filepath.Join(m.cacheDir, "pinned_groups.json")
	if data, err := json.MarshalIndent(m.pinnedGroups, "", "  "); err == nil {
		os.WriteFile(pinnedFile, data, 0644)
	}
}

func (m *model) isPinned(group string) bool {
	for _, pinned := range m.pinnedGroups {
		if pinned == group {
			return true
		}
	}
	return false
}

func (m *model) pinGroup(group string) {
	if len(m.pinnedGroups) >= 5 {
		m.statusMsg = "Maximum 5 groups can be pinned"
		return
	}
	if !m.isPinned(group) {
		m.pinnedGroups = append(m.pinnedGroups, group)
		m.savePinnedGroups()
		m.statusMsg = fmt.Sprintf("Pinned: %s", group)
	} else {
		m.statusMsg = "Group already pinned"
	}
}

func (m *model) unpinGroup(group string) {
	for i, pinned := range m.pinnedGroups {
		if pinned == group {
			m.pinnedGroups = append(m.pinnedGroups[:i], m.pinnedGroups[i+1:]...)
			m.savePinnedGroups()
			m.statusMsg = fmt.Sprintf("Unpinned: %s", group)
			return
		}
	}
	m.statusMsg = "Group not pinned"
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		initializeAWS(),
		loadLogGroups(m.cacheDir),
	)
}

func initializeAWS() tea.Cmd {
	return func() tea.Msg {
		cfg, err := config.LoadDefaultConfig(context.TODO())
		if err != nil {
			return logGroupsMsg{err: fmt.Errorf("failed to load AWS config: %w", err)}
		}

		client := cloudwatchlogs.NewFromConfig(cfg)
		return awsClientMsg{client: client}
	}
}

type awsClientMsg struct {
	client *cloudwatchlogs.Client
}

func loadLogGroups(cacheDir string) tea.Cmd {
	return func() tea.Msg {
		cacheFile := filepath.Join(cacheDir, "log_groups.json")

		// Try to load from cache first
		if data, err := os.ReadFile(cacheFile); err == nil {
			var groups []string
			if json.Unmarshal(data, &groups) == nil {
				return logGroupsMsg{groups: groups}
			}
		}

		// If cache doesn't exist or is invalid, return empty to trigger fetch
		return logGroupsMsg{groups: []string{}}
	}
}

func forceRefreshLogGroups(client *cloudwatchlogs.Client, cacheDir string) tea.Cmd {
	return func() tea.Msg {
		// Bypass cache and fetch fresh data from AWS
		return fetchLogGroups(client, cacheDir)()
	}
}

func fetchLogGroups(client *cloudwatchlogs.Client, cacheDir string) tea.Cmd {
	return func() tea.Msg {
		if client == nil {
			return logGroupsMsg{err: fmt.Errorf("AWS client not initialized")}
		}

		var allGroups []string
		input := &cloudwatchlogs.DescribeLogGroupsInput{}

		for {
			result, err := client.DescribeLogGroups(context.TODO(), input)
			if err != nil {
				return logGroupsMsg{err: fmt.Errorf("failed to describe log groups: %w", err)}
			}

			for _, group := range result.LogGroups {
				if group.LogGroupName != nil {
					allGroups = append(allGroups, *group.LogGroupName)
				}
			}

			if result.NextToken == nil {
				break
			}
			input.NextToken = result.NextToken
		}

		// Cache the results
		cacheFile := filepath.Join(cacheDir, "log_groups.json")
		if data, err := json.MarshalIndent(allGroups, "", "  "); err == nil {
			os.WriteFile(cacheFile, data, 0644)
		}

		return logGroupsMsg{groups: allGroups}
	}
}

func fetchLogStreams(client *cloudwatchlogs.Client, logGroupName string) tea.Cmd {
	return func() tea.Msg {
		if client == nil {
			return logStreamsMsg{logGroup: logGroupName, err: fmt.Errorf("AWS client not initialized")}
		}

		descending := true
		limit := int32(10)
		input := &cloudwatchlogs.DescribeLogStreamsInput{
			LogGroupName: &logGroupName,
			OrderBy:      "LastEventTime",
			Descending:   &descending,
			Limit:        &limit,
		}

		result, err := client.DescribeLogStreams(context.TODO(), input)
		if err != nil {
			return logStreamsMsg{logGroup: logGroupName, err: fmt.Errorf("failed to describe log streams: %w", err)}
		}

		var streams []string
		for _, stream := range result.LogStreams {
			if stream.LogStreamName != nil {
				streams = append(streams, *stream.LogStreamName)
			}
		}

		return logStreamsMsg{logGroup: logGroupName, streams: streams}
	}
}

func startLogTailing(client *cloudwatchlogs.Client, logGroup, logStream string) tea.Cmd {
	return func() tea.Msg {
		return logEventMsg{
			logGroup:  logGroup,
			logStream: logStream,
			events:    []string{fmt.Sprintf("Started tailing %s/%s", logGroup, logStream)},
			nextToken: "",
		}
	}
}

func pollLogEvents(client *cloudwatchlogs.Client, logGroup, logStream, lastToken string) tea.Cmd {
	return func() tea.Msg {
		startFromHead := false
		input := &cloudwatchlogs.GetLogEventsInput{
			LogGroupName:  &logGroup,
			LogStreamName: &logStream,
			StartFromHead: &startFromHead,
		}

		if lastToken != "" {
			input.NextToken = &lastToken
		}

		result, err := client.GetLogEvents(context.TODO(), input)
		if err != nil {
			return logEventMsg{
				logGroup:  logGroup,
				logStream: logStream,
				err:       err,
			}
		}

		var newEvents []string
		for _, event := range result.Events {
			if event.Message != nil {
				timestamp := time.UnixMilli(*event.Timestamp).Format("15:04:05")
				newEvents = append(newEvents, fmt.Sprintf("[%s] %s", timestamp, *event.Message))
			}
		}

		nextToken := ""
		if result.NextForwardToken != nil {
			nextToken = *result.NextForwardToken
		}

		return logEventMsg{
			logGroup:  logGroup,
			logStream: logStream,
			events:    newEvents,
			nextToken: nextToken,
		}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.terminalWidth = msg.Width
		m.terminalHeight = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit

		case key.Matches(msg, keys.Tab):
			if m.ready {
				if m.currentTab == 0 && len(m.pinnedGroups) > 0 {
					m.currentTab = 1
					// Fetch streams for the first pinned group if not already loaded
					firstGroup := m.pinnedGroups[m.selectedPinnedTab]
					if _, exists := m.logStreams[firstGroup]; !exists && m.client != nil {
						m.loadingStreams = true
						return m, fetchLogStreams(m.client, firstGroup)
					}
				} else if m.currentTab == 1 {
					m.currentTab = 0
				} else if m.currentTab == 2 {
					m.currentTab = 1
				}
			}
			return m, nil

		case key.Matches(msg, keys.Escape):
			if m.currentTab == 2 {
				m.currentTab = 1
			} else if m.currentTab == 1 && m.streamTailingModes[m.selectedPinnedTab] {
				// Stop tailing and return to streams list for current pinned group
				m.streamTailingModes[m.selectedPinnedTab] = false
				if tail, exists := m.tailingGroups[m.currentTailKeys[m.selectedPinnedTab]]; exists {
					tail.IsActive = false
				}
				m.currentTailKeys[m.selectedPinnedTab] = ""
			}
			return m, nil

		case key.Matches(msg, keys.Number1):
			if m.currentTab == 1 && len(m.pinnedGroups) >= 1 {
				m.selectedPinnedTab = 0
				// Only reset stream navigation if not in tailing mode for this group
				if !m.streamTailingModes[0] {
					m.streamSelectedIdx = 0
					m.streamScrollOffset = 0
				}
				group := m.pinnedGroups[0]
				if _, exists := m.logStreams[group]; !exists && m.client != nil {
					m.loadingStreams = true
					return m, fetchLogStreams(m.client, group)
				}
			}
			return m, nil

		case key.Matches(msg, keys.Number2):
			if m.currentTab == 1 && len(m.pinnedGroups) >= 2 {
				m.selectedPinnedTab = 1
				// Only reset stream navigation if not in tailing mode for this group
				if !m.streamTailingModes[1] {
					m.streamSelectedIdx = 0
					m.streamScrollOffset = 0
				}
				group := m.pinnedGroups[1]
				if _, exists := m.logStreams[group]; !exists && m.client != nil {
					m.loadingStreams = true
					return m, fetchLogStreams(m.client, group)
				}
			}
			return m, nil

		case key.Matches(msg, keys.Number3):
			if m.currentTab == 1 && len(m.pinnedGroups) >= 3 {
				m.selectedPinnedTab = 2
				// Only reset stream navigation if not in tailing mode for this group
				if !m.streamTailingModes[2] {
					m.streamSelectedIdx = 0
					m.streamScrollOffset = 0
				}
				group := m.pinnedGroups[2]
				if _, exists := m.logStreams[group]; !exists && m.client != nil {
					m.loadingStreams = true
					return m, fetchLogStreams(m.client, group)
				}
			}
			return m, nil

		case key.Matches(msg, keys.Number4):
			if m.currentTab == 1 && len(m.pinnedGroups) >= 4 {
				m.selectedPinnedTab = 3
				// Only reset stream navigation if not in tailing mode for this group
				if !m.streamTailingModes[3] {
					m.streamSelectedIdx = 0
					m.streamScrollOffset = 0
				}
				group := m.pinnedGroups[3]
				if _, exists := m.logStreams[group]; !exists && m.client != nil {
					m.loadingStreams = true
					return m, fetchLogStreams(m.client, group)
				}
			}
			return m, nil

		case key.Matches(msg, keys.Number5):
			if m.currentTab == 1 && len(m.pinnedGroups) >= 5 {
				m.selectedPinnedTab = 4
				// Only reset stream navigation if not in tailing mode for this group
				if !m.streamTailingModes[4] {
					m.streamSelectedIdx = 0
					m.streamScrollOffset = 0
				}
				group := m.pinnedGroups[4]
				if _, exists := m.logStreams[group]; !exists && m.client != nil {
					m.loadingStreams = true
					return m, fetchLogStreams(m.client, group)
				}
			}
			return m, nil

		case key.Matches(msg, keys.Refresh):
			if m.client != nil && m.ready {
				if m.currentTab == 0 {
					m.loading = true
					m.statusMsg = "Refreshing from AWS..."
					return m, tea.Batch(
						m.spinner.Tick,
						forceRefreshLogGroups(m.client, m.cacheDir),
					)
				} else if m.currentTab == 1 && len(m.pinnedGroups) > 0 {
					// Refresh log streams for current pinned group
					currentGroup := m.pinnedGroups[m.selectedPinnedTab]
					m.loadingStreams = true
					m.statusMsg = "Refreshing log streams..."
					return m, fetchLogStreams(m.client, currentGroup)
				}
			}
			return m, nil

		case key.Matches(msg, keys.Enter):
			if m.currentTab == 0 && m.ready && len(m.filteredGroups) > 0 && m.selectedIndex < len(m.filteredGroups) {
				selectedGroup := m.filteredGroups[m.selectedIndex]
				m.statusMsg = fmt.Sprintf("Selected: %s (log streaming coming soon!)", selectedGroup)
				return m, nil
			} else if m.currentTab == 1 && len(m.pinnedGroups) > 0 && !m.streamTailingModes[m.selectedPinnedTab] {
				// Start tailing the selected log stream in streams tab
				currentGroup := m.pinnedGroups[m.selectedPinnedTab]
				if streams, exists := m.logStreams[currentGroup]; exists && len(streams) > 0 && m.streamSelectedIdx < len(streams) {
					selectedStream := streams[m.streamSelectedIdx]

					// Create or reactivate tailing state for this combination
					key := currentGroup + "/" + selectedStream
					if tail, exists := m.tailingGroups[key]; exists {
						// Reactivate existing tail and reset state completely
						tail.IsActive = true
						tail.AutoScroll = true
						tail.ScrollPos = 0
						tail.LastToken = ""    // Reset token to get fresh logs
						tail.Logs = []string{} // Clear old logs to start fresh
					} else {
						// Create new tail state
						m.tailingGroups[key] = &TailState{
							LogGroup:   currentGroup,
							LogStream:  selectedStream,
							Logs:       []string{},
							IsActive:   true,
							AutoScroll: true,
						}
					}

					// Enable tailing mode in streams tab for this pinned group
					m.streamTailingModes[m.selectedPinnedTab] = true
					m.currentTailKeys[m.selectedPinnedTab] = key
					m.statusMsg = fmt.Sprintf("Started tailing %s/%s", currentGroup, selectedStream)
					// Start fresh polling immediately
					return m, pollLogEvents(m.client, currentGroup, selectedStream, "")
				}
			}
			return m, nil

		case key.Matches(msg, keys.Pin):
			if m.currentTab == 0 && m.ready && len(m.filteredGroups) > 0 && m.selectedIndex < len(m.filteredGroups) {
				selectedGroup := m.filteredGroups[m.selectedIndex]
				if m.isPinned(selectedGroup) {
					m.unpinGroup(selectedGroup)
				} else {
					m.pinGroup(selectedGroup)
				}
				return m, nil
			}
			return m, nil

		case msg.Type == tea.KeyUp:
			if m.ready {
				if m.currentTab == 0 && len(m.filteredGroups) > 0 {
					if m.selectedIndex > 0 {
						m.selectedIndex--
						// Adjust scroll offset if needed
						if m.selectedIndex < m.scrollOffset {
							m.scrollOffset = m.selectedIndex
						}
					}
				} else if m.currentTab == 1 && len(m.pinnedGroups) > 0 && !m.streamTailingModes[m.selectedPinnedTab] {
					currentGroup := m.pinnedGroups[m.selectedPinnedTab]
					if streams, exists := m.logStreams[currentGroup]; exists && len(streams) > 0 {
						if m.streamSelectedIdx > 0 {
							m.streamSelectedIdx--
							if m.streamSelectedIdx < m.streamScrollOffset {
								m.streamScrollOffset = m.streamSelectedIdx
							}
						}
					}
				} else if m.currentTab == 1 && m.streamTailingModes[m.selectedPinnedTab] {
					// Navigate through tailing logs in streams tab - handle wrapped text
					if tail, exists := m.tailingGroups[m.currentTailKeys[m.selectedPinnedTab]]; exists && tail.IsActive && len(tail.Logs) > 0 {
						if tail.ScrollPos > 0 {
							tail.ScrollPos--
							tail.AutoScroll = false
						}
					}
				} else if m.currentTab == 2 {
					// Navigate through tailing logs - disable auto-scroll if user scrolls up
					for _, tail := range m.tailingGroups {
						if tail.IsActive && len(tail.Logs) > 0 {
							if tail.ScrollPos > 0 {
								tail.ScrollPos--
								tail.AutoScroll = false
							}
							break
						}
					}
				}
			}
			return m, nil

		case msg.Type == tea.KeyDown:
			if m.ready {
				if m.currentTab == 0 && len(m.filteredGroups) > 0 {
					if m.selectedIndex < len(m.filteredGroups)-1 {
						m.selectedIndex++
						// Adjust scroll offset if needed
						maxVisible := 10 // Number of items visible in the box
						if m.selectedIndex >= m.scrollOffset+maxVisible {
							m.scrollOffset = m.selectedIndex - maxVisible + 1
						}
					}
				} else if m.currentTab == 1 && len(m.pinnedGroups) > 0 && !m.streamTailingModes[m.selectedPinnedTab] {
					currentGroup := m.pinnedGroups[m.selectedPinnedTab]
					if streams, exists := m.logStreams[currentGroup]; exists && len(streams) > 0 {
						if m.streamSelectedIdx < len(streams)-1 {
							m.streamSelectedIdx++
							maxVisible := m.calculateMaxVisible()
							if m.streamSelectedIdx >= m.streamScrollOffset+maxVisible {
								m.streamScrollOffset = m.streamSelectedIdx - maxVisible + 1
							}
						}
					}
				} else if m.currentTab == 1 && m.streamTailingModes[m.selectedPinnedTab] {
					// Navigate through tailing logs in streams tab
					if tail, exists := m.tailingGroups[m.currentTailKeys[m.selectedPinnedTab]]; exists && tail.IsActive && len(tail.Logs) > 0 {
						// Calculate total wrapped lines for proper scrolling
						contentWidth := m.terminalWidth - 16
						if contentWidth < 20 {
							contentWidth = 20
						}

						var totalWrappedLines int
						for _, logLine := range tail.Logs {
							wrapped := wrapText(logLine, contentWidth)
							totalWrappedLines += len(wrapped)
						}

						maxVisible := m.calculateMaxVisible()
						if tail.ScrollPos < totalWrappedLines-maxVisible {
							tail.ScrollPos++
							// Check if we're at the bottom after scrolling
							if tail.ScrollPos >= totalWrappedLines-maxVisible {
								tail.AutoScroll = true
							} else {
								tail.AutoScroll = false
							}
						}
					}

				} else if m.currentTab == 2 {
					// Navigate through tailing logs - disable auto-scroll if user scrolls down manually
					for _, tail := range m.tailingGroups {
						if tail.IsActive && len(tail.Logs) > 0 {
							maxVisible := m.calculateMaxVisible()
							if tail.ScrollPos < len(tail.Logs)-maxVisible {
								tail.ScrollPos++
								// Check if we're at the bottom after scrolling
								if tail.ScrollPos >= len(tail.Logs)-maxVisible {
									tail.AutoScroll = true
								} else {
									tail.AutoScroll = false
								}
							}
							break
						}
					}
				}
			}
			return m, nil

		case key.Matches(msg, keys.PageUp):
			if m.ready {
				if m.currentTab == 0 && len(m.filteredGroups) > 0 {
					m.selectedIndex -= 10
					if m.selectedIndex < 0 {
						m.selectedIndex = 0
					}
					if m.selectedIndex < m.scrollOffset {
						m.scrollOffset = m.selectedIndex
					}
				}
			}
			return m, nil

		case key.Matches(msg, keys.PageDown):
			if m.ready {
				if m.currentTab == 0 && len(m.filteredGroups) > 0 {
					m.selectedIndex += 10
					if m.selectedIndex >= len(m.filteredGroups) {
						m.selectedIndex = len(m.filteredGroups) - 1
					}
					maxVisible := 10
					if m.selectedIndex >= m.scrollOffset+maxVisible {
						m.scrollOffset = m.selectedIndex - maxVisible + 1
					}
				}
			}
			return m, nil

		case key.Matches(msg, keys.Home):
			if m.ready {
				if m.currentTab == 0 && len(m.filteredGroups) > 0 {
					m.selectedIndex = 0
					m.scrollOffset = 0
				} else if m.currentTab == 1 && len(m.pinnedGroups) > 0 && !m.streamTailingModes[m.selectedPinnedTab] {
					m.streamSelectedIdx = 0
					m.streamScrollOffset = 0
				} else if m.currentTab == 1 && m.streamTailingModes[m.selectedPinnedTab] {
					if tail, exists := m.tailingGroups[m.currentTailKeys[m.selectedPinnedTab]]; exists {
						tail.ScrollPos = 0
						tail.AutoScroll = false
					}
				} else if m.currentTab == 2 {
					for _, tail := range m.tailingGroups {
						if tail.IsActive {
							tail.ScrollPos = 0
							tail.AutoScroll = false
							break
						}
					}
				}
			}
			return m, nil

		case key.Matches(msg, keys.End):
			if m.ready {
				if m.currentTab == 0 && len(m.filteredGroups) > 0 {
					m.selectedIndex = len(m.filteredGroups) - 1
					maxVisible := 10
					if m.selectedIndex >= maxVisible {
						m.scrollOffset = m.selectedIndex - maxVisible + 1
					} else {
						m.scrollOffset = 0
					}
				} else if m.currentTab == 1 && len(m.pinnedGroups) > 0 && !m.streamTailingModes[m.selectedPinnedTab] {
					currentGroup := m.pinnedGroups[m.selectedPinnedTab]
					if streams, exists := m.logStreams[currentGroup]; exists && len(streams) > 0 {
						m.streamSelectedIdx = len(streams) - 1
						maxVisible := m.calculateMaxVisible()
						if m.streamSelectedIdx >= maxVisible {
							m.streamScrollOffset = m.streamSelectedIdx - maxVisible + 1
						} else {
							m.streamScrollOffset = 0
						}
					}
				} else if m.currentTab == 1 && m.streamTailingModes[m.selectedPinnedTab] {
					if tail, exists := m.tailingGroups[m.currentTailKeys[m.selectedPinnedTab]]; exists && len(tail.Logs) > 0 {
						// Calculate total wrapped lines for proper end positioning
						contentWidth := m.terminalWidth - 16
						if contentWidth < 20 {
							contentWidth = 20
						}

						var totalWrappedLines int
						for _, logLine := range tail.Logs {
							wrapped := wrapText(logLine, contentWidth)
							totalWrappedLines += len(wrapped)
						}

						maxVisible := m.calculateMaxVisible()
						tail.ScrollPos = totalWrappedLines - maxVisible
						if tail.ScrollPos < 0 {
							tail.ScrollPos = 0
						}
						tail.AutoScroll = true
					}
				} else if m.currentTab == 2 {
					for _, tail := range m.tailingGroups {
						if tail.IsActive {
							tail.ScrollPos = 0
							tail.AutoScroll = false
							break
						}
					}
				}
			}
			return m, nil

		case key.Matches(msg, keys.End):
			if m.ready {
				if m.currentTab == 0 && len(m.filteredGroups) > 0 {
					m.selectedIndex = len(m.filteredGroups) - 1
					maxVisible := 10
					m.scrollOffset = m.selectedIndex - maxVisible + 1
					if m.scrollOffset < 0 {
						m.scrollOffset = 0
					}
				} else if m.currentTab == 1 && len(m.pinnedGroups) > 0 {
					currentGroup := m.pinnedGroups[m.selectedPinnedTab]
					if streams, exists := m.logStreams[currentGroup]; exists && len(streams) > 0 {
						m.streamSelectedIdx = len(streams) - 1
						maxVisible := m.calculateMaxVisible()
						m.streamScrollOffset = m.streamSelectedIdx - maxVisible + 1
						if m.streamScrollOffset < 0 {
							m.streamScrollOffset = 0
						}
					}
				} else if m.currentTab == 2 {
					for _, tail := range m.tailingGroups {
						if tail.IsActive && len(tail.Logs) > 0 {
							maxVisible := m.calculateMaxVisible()
							tail.ScrollPos = len(tail.Logs) - maxVisible
							if tail.ScrollPos < 0 {
								tail.ScrollPos = 0
							}
							tail.AutoScroll = true
							break
						}
					}
				}
			}
			return m, nil
		}

		// Handle search input only if ready and on log groups tab
		if m.ready && m.currentTab == 0 {
			oldValue := m.searchInput.Value()
			m.searchInput, cmd = m.searchInput.Update(msg)
			if m.searchInput.Value() != oldValue {
				m.filteredGroups = filterLogGroups(m.logGroups, m.searchInput.Value())
				m.selectedIndex = 0 // Reset selection when search changes
				m.scrollOffset = 0  // Reset scroll when search changes
			}
		}

	case awsClientMsg:
		m.client = msg.client
		// If we have an empty cache, fetch log groups
		if len(m.logGroups) == 0 {
			return m, fetchLogGroups(m.client, m.cacheDir)
		}
		// Otherwise, we're ready to go
		m.loading = false
		m.ready = true
		m.searchInput.Focus()
		m.filteredGroups = filterLogGroups(m.logGroups, m.searchInput.Value())

	case logGroupsMsg:
		if msg.err != nil {
			m.err = msg.err
			m.loading = false
		} else {
			m.logGroups = msg.groups
			m.loading = false

			// If we have groups and AWS client, we're ready
			if len(m.logGroups) > 0 && m.client != nil {
				m.ready = true
				m.searchInput.Focus()
				m.filteredGroups = filterLogGroups(m.logGroups, m.searchInput.Value())
				m.statusMsg = fmt.Sprintf("Loaded %d log groups from cache", len(m.logGroups))
			} else if m.client != nil {
				// We have client but no cached groups, fetch them
				m.statusMsg = "No cache found, fetching log groups from AWS..."
				return m, fetchLogGroups(m.client, m.cacheDir)
			}
		}

	case logStreamsMsg:
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Error loading streams: %s", msg.err.Error())
		} else {
			m.logStreams[msg.logGroup] = msg.streams
			m.statusMsg = fmt.Sprintf("Loaded %d streams for %s", len(msg.streams), msg.logGroup)
		}
		m.loadingStreams = false

	case logEventMsg:
		var cmds []tea.Cmd
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Error tailing logs: %s", msg.err.Error())
		} else {
			key := msg.logGroup + "/" + msg.logStream
			if tail, exists := m.tailingGroups[key]; exists {
				// Add new events to the tail
				if len(msg.events) > 0 {
					tail.Logs = append(tail.Logs, msg.events...)
				}

				// Limit log history to prevent memory issues
				if len(tail.Logs) > 1000 {
					tail.Logs = tail.Logs[len(tail.Logs)-1000:]
				}

				// Auto-scroll to bottom if enabled
				if tail.AutoScroll {
					// Calculate content width for wrapping
					contentWidth := m.terminalWidth - 16
					if contentWidth < 20 {
						contentWidth = 20
					}

					// Calculate total wrapped lines
					var totalWrappedLines int
					for _, logLine := range tail.Logs {
						wrapped := wrapText(logLine, contentWidth)
						totalWrappedLines += len(wrapped)
					}

					maxVisible := m.calculateMaxVisible()
					if totalWrappedLines > maxVisible {
						tail.ScrollPos = totalWrappedLines - maxVisible
					}
				}

				tail.LastToken = msg.nextToken

				// Schedule next poll if we're still tailing (either in tab 2 or streams tab tailing mode)
				tailingInStreamsTab := false
				if m.currentTab == 1 {
					for pinnedIdx, tailKey := range m.currentTailKeys {
						if m.streamTailingModes[pinnedIdx] && tailKey == key {
							tailingInStreamsTab = true
							break
						}
					}
				}
				if (m.currentTab == 2 || tailingInStreamsTab) && tail.IsActive {
					cmds = append(cmds, tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
						return pollLogEvents(m.client, msg.logGroup, msg.logStream, msg.nextToken)()
					}))
				}
			}
		}
		return m, tea.Batch(cmds...)

	case spinner.TickMsg:
		if m.loading || m.loadingStreams {
			m.spinner, cmd = m.spinner.Update(msg)
		}
	}

	return m, cmd
}

// calculateMaxVisible returns the dynamic height for log boxes (70% of terminal height)
func (m model) calculateMaxVisible() int {
	maxVisible := int(float64(m.terminalHeight)*0.7) - 5 // 70% height minus UI elements (tabs + spacing)
	if maxVisible < 12 {
		maxVisible = 12 // Minimum height for good usability
	}
	return maxVisible
}

// wrapText wraps long text lines to fit within the specified width
// Preserves word boundaries when possible
func wrapText(text string, width int) []string {
	if width <= 0 {
		return []string{text}
	}

	var wrapped []string
	lines := strings.Split(text, "\n")

	for _, line := range lines {
		if len(line) <= width {
			wrapped = append(wrapped, line)
		} else {
			// Try to break at word boundaries
			remaining := line
			for len(remaining) > width {
				// Find the best break point within the width limit
				breakPoint := width

				// Look backwards from the width limit to find a space
				for i := width - 1; i > width/2 && i < len(remaining); i-- {
					if remaining[i] == ' ' || remaining[i] == '\t' {
						breakPoint = i
						break
					}
				}

				// If no good break point found, just break at width
				if breakPoint >= len(remaining) {
					breakPoint = width
				}

				wrapped = append(wrapped, remaining[:breakPoint])
				remaining = strings.TrimLeft(remaining[breakPoint:], " \t")
			}

			if len(remaining) > 0 {
				wrapped = append(wrapped, remaining)
			}
		}
	}

	return wrapped
}

func filterLogGroups(logGroups []string, query string) []string {
	if len(logGroups) == 0 {
		return []string{}
	}

	if query == "" {
		return logGroups
	}

	var filteredGroups []string
	queryLower := strings.ToLower(query)
	for _, group := range logGroups {
		if strings.Contains(strings.ToLower(group), queryLower) {
			filteredGroups = append(filteredGroups, group)
			// Limit search results to 50 for better performance
			if len(filteredGroups) >= 50 {
				break
			}
		}
	}
	return filteredGroups
}

func (m model) View() string {
	var sections []string

	// Tab headers
	var tabSection string
	if m.currentTab == 0 {
		tabSection = activeTabStyle.Render("Log Groups") + tabStyle.Render("Log Streams")
	} else {
		tabSection = tabStyle.Render("Log Groups") + activeTabStyle.Render("Log Streams")
	}
	sections = append(sections, tabSection)
	sections = append(sections, "")

	if m.currentTab == 0 {
		return m.renderLogGroupsTab(sections)
	} else if m.currentTab == 1 {
		return m.renderLogStreamsTab(sections)
	} else {
		return m.renderLogTailingTab(sections)
	}
}

func (m model) renderLogGroupsTab(sections []string) string {

	// Search bar
	var searchSection string
	if m.ready {
		searchSection = searchStyle.Render("🔍 " + m.searchInput.View())
	} else {
		searchSection = disabledSearchStyle.Render("🔍 Search log groups... (loading)")
	}
	sections = append(sections, searchSection)

	// Buttons
	var buttonSection string
	if m.ready {
		buttonSection = buttonStyle.Render("Refresh (ctrl+r)")
	} else {
		buttonSection = lipgloss.NewStyle().
			Background(lipgloss.Color("240")).
			Foreground(lipgloss.Color("243")).
			Padding(0, 2).
			Margin(0, 1).
			Render("Refresh (ctrl+r)")
	}
	sections = append(sections, buttonSection)
	sections = append(sections, "")

	// Status
	if m.loading {
		sections = append(sections, statusStyle.Render(m.spinner.View()+" Loading log groups..."))
	} else if m.err != nil {
		sections = append(sections, errorStyle.Render("❌ Error: "+m.err.Error()))
	} else if m.ready {
		groupCount := len(m.filteredGroups)
		totalCount := len(m.logGroups)
		if m.statusMsg != "" {
			sections = append(sections, successStyle.Render("✅ "+m.statusMsg))
		} else {
			currentPos := fmt.Sprintf("Item %d of %d", m.selectedIndex+1, groupCount)
			if groupCount != totalCount {
				currentPos += fmt.Sprintf(" (filtered from %d total)", totalCount)
			}
			sections = append(sections, statusStyle.Render("✅ "+currentPos))
		}
	}

	// Log groups list in a scrollable box
	if m.ready && len(m.filteredGroups) > 0 {
		sections = append(sections, "")

		var boxContent []string
		maxVisible := 10

		// Calculate visible range
		start := m.scrollOffset
		end := start + maxVisible
		if end > len(m.filteredGroups) {
			end = len(m.filteredGroups)
		}

		// No scroll indicators needed

		// Add visible log groups
		for i := start; i < end; i++ {
			group := m.filteredGroups[i]
			prefix := fmt.Sprintf("%d. ", i+1)

			// Add pin indicator
			pinIndicator := " "
			if m.isPinned(group) {
				pinIndicator = "📌"
			}

			if i == m.selectedIndex {
				// Highlight selected item
				boxContent = append(boxContent, highlightStyle.Render("▶ "+prefix+pinIndicator+group))
			} else {
				boxContent = append(boxContent, "  "+prefix+pinIndicator+group)
			}
		}

		// Add padding to fill the box height
		for len(boxContent) < maxVisible {
			boxContent = append(boxContent, "")
		}

		// Create the box with content
		boxContentStr := strings.Join(boxContent, "\n")
		sections = append(sections, logGroupBoxStyle.Render(boxContentStr))
	}

	// Pinned groups section
	if len(m.pinnedGroups) > 0 {
		sections = append(sections, "")
		sections = append(sections, titleStyle.Render("📌 Pinned Log Groups"))

		var pinnedContent []string
		for i, group := range m.pinnedGroups {
			pinnedContent = append(pinnedContent, fmt.Sprintf("%d. %s", i+1, group))
		}

		// Add padding to fill the box height
		for len(pinnedContent) < 5 {
			pinnedContent = append(pinnedContent, "")
		}

		pinnedContentStr := strings.Join(pinnedContent, "\n")
		sections = append(sections, pinnedBoxStyle.Render(pinnedContentStr))
	}

	// Help
	if m.ready && len(m.filteredGroups) > 0 {
		tabHelp := ""
		if len(m.pinnedGroups) > 0 {
			tabHelp = " • tab to switch to streams"
		}
		sections = append(sections, statusStyle.Render("Press ↑/↓ to navigate • enter to select • enter to pin/unpin • ctrl+r to refresh"+tabHelp+" • ctrl+c/q to quit"))
	} else {
		sections = append(sections, statusStyle.Render("Press ctrl+c/q to quit • ctrl+r to refresh"))
	}

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m model) renderLogTailingTab(sections []string) string {
	// Show active tailing sessions
	activeTails := make([]*TailState, 0)
	for _, tail := range m.tailingGroups {
		if tail.IsActive {
			activeTails = append(activeTails, tail)
		}
	}

	if len(activeTails) == 0 {
		sections = append(sections, statusStyle.Render("No active log tails"))
		sections = append(sections, "")
		sections = append(sections, statusStyle.Render("Press esc to go back • ctrl+c/q to quit"))
		return lipgloss.JoinVertical(lipgloss.Left, sections...)
	}

	// Show the first active tail for now (can be extended for multi-tail switching)
	tail := activeTails[0]

	// Title showing what we're tailing
	sections = append(sections, titleStyle.Render(fmt.Sprintf("Tailing: %s → %s", tail.LogGroup, tail.LogStream)))

	// Log content box
	if len(tail.Logs) == 0 {
		sections = append(sections, statusStyle.Render("Waiting for log events..."))
	} else {
		var logContent []string
		maxVisible := m.calculateMaxVisible()

		// Calculate content width (account for padding and borders)
		contentWidth := m.terminalWidth - 16 // Account for padding, borders, and margins
		if contentWidth < 20 {
			contentWidth = 20 // Minimum content width
		}

		// Wrap and flatten all logs first
		var wrappedLogs []string
		for _, logLine := range tail.Logs {
			wrapped := wrapText(logLine, contentWidth)
			wrappedLogs = append(wrappedLogs, wrapped...)
		}

		// Now apply scrolling to the wrapped lines
		start := tail.ScrollPos
		end := start + maxVisible
		if end > len(wrappedLogs) {
			end = len(wrappedLogs)
		}

		// Show visible wrapped lines
		for i := start; i < end; i++ {
			logContent = append(logContent, wrappedLogs[i])
		}

		// Add padding to fill the box height
		for len(logContent) < maxVisible {
			logContent = append(logContent, "")
		}

		// Create the full-width log box with fixed height
		logContentStr := strings.Join(logContent, "\n")
		boxWidth := m.terminalWidth - 8 // Account for padding and borders
		if boxWidth < 40 {
			boxWidth = 40 // Minimum width
		}
		boxHeight := maxVisible + 2 // Add minimal padding for borders
		fullWidthStyle := logStreamBoxStyle.Copy().Width(boxWidth).Height(boxHeight)
		sections = append(sections, fullWidthStyle.Render(logContentStr))

		// Status
		scrollStatus := ""
		if tail.AutoScroll {
			scrollStatus = " (auto-scrolling)"
		} else {
			scrollStatus = fmt.Sprintf(" (line %d-%d of %d)", start+1, end, len(wrappedLogs))
		}
		sections = append(sections, statusStyle.Render("✅ Active"+scrollStatus))
	}

	sections = append(sections, statusStyle.Render("Press ↑/↓ to scroll • end to go to bottom • esc to go back • ctrl+c/q to quit"))

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m model) renderLogStreamsTab(sections []string) string {
	if len(m.pinnedGroups) == 0 {
		sections = append(sections, statusStyle.Render("No pinned log groups. Pin some groups in the Log Groups tab first."))
		sections = append(sections, "")
		sections = append(sections, statusStyle.Render("Press tab to go back • ctrl+c/q to quit"))
		return lipgloss.JoinVertical(lipgloss.Left, sections...)
	}

	// Pinned group boxes - single line format
	var pinnedBoxes []string
	for i, group := range m.pinnedGroups {
		boxNum := strconv.Itoa(i + 1)

		// Get the last word after slashes
		parts := strings.Split(group, "/")
		shortName := parts[len(parts)-1]

		// Truncate long names to keep boxes compact
		if len(shortName) > 12 {
			shortName = shortName[:9] + "..."
		}

		// Add tailing indicator if this group is currently tailing
		tailIndicator := ""
		if m.streamTailingModes[i] {
			tailIndicator = "🔴" // Red circle to indicate active tailing
		}

		boxContent := fmt.Sprintf("%s%s %s", boxNum, tailIndicator, shortName)

		// Set width based on the content with minimum size
		boxWidth := len(boxContent) + 2 // Add padding
		if boxWidth < 8 {
			boxWidth = 8 // Minimum width
		}

		if i == m.selectedPinnedTab {
			boxStyle := activePinnedTabBoxStyle.Copy().Width(boxWidth)
			pinnedBoxes = append(pinnedBoxes, boxStyle.Render(boxContent))
		} else {
			boxStyle := pinnedTabBoxStyle.Copy().Width(boxWidth)
			pinnedBoxes = append(pinnedBoxes, boxStyle.Render(boxContent))
		}
	}
	sections = append(sections, lipgloss.JoinHorizontal(lipgloss.Top, pinnedBoxes...))

	// Current log group info
	currentGroup := m.pinnedGroups[m.selectedPinnedTab]

	if m.streamTailingModes[m.selectedPinnedTab] {
		// Show tailing view within streams tab
		if tail, exists := m.tailingGroups[m.currentTailKeys[m.selectedPinnedTab]]; exists && tail.IsActive {
			// Count how many groups are currently tailing
			activeTailCount := 0
			for _, isTailing := range m.streamTailingModes {
				if isTailing {
					activeTailCount++
				}
			}

			// Compact title with essential info
			parts := strings.Split(tail.LogGroup, "/")
			shortGroup := parts[len(parts)-1]
			titleText := fmt.Sprintf("🔴 %s → %s", shortGroup, tail.LogStream)
			if activeTailCount > 1 {
				titleText += fmt.Sprintf(" (%d/%d)", m.selectedPinnedTab+1, activeTailCount)
			}
			sections = append(sections, titleStyle.Render(titleText))

			// Log content box
			if len(tail.Logs) == 0 {
				sections = append(sections, statusStyle.Render("Waiting for log events..."))
			} else {
				var logContent []string
				maxVisible := m.calculateMaxVisible()

				// Calculate content width (account for padding and borders)
				contentWidth := m.terminalWidth - 16 // Account for padding, borders, and margins
				if contentWidth < 20 {
					contentWidth = 20 // Minimum content width
				}

				// Wrap and flatten all logs first
				var wrappedLogs []string
				for _, logLine := range tail.Logs {
					wrapped := wrapText(logLine, contentWidth)
					wrappedLogs = append(wrappedLogs, wrapped...)
				}

				// Now apply scrolling to the wrapped lines
				start := tail.ScrollPos
				end := start + maxVisible
				if end > len(wrappedLogs) {
					end = len(wrappedLogs)
				}

				// Show visible wrapped lines
				for i := start; i < end; i++ {
					logContent = append(logContent, wrappedLogs[i])
				}

				// Add padding to fill the box height
				for len(logContent) < maxVisible {
					logContent = append(logContent, "")
				}

				// Create the full-width log box with fixed height
				logContentStr := strings.Join(logContent, "\n")
				boxWidth := m.terminalWidth - 8 // Account for padding and borders
				if boxWidth < 40 {
					boxWidth = 40 // Minimum width
				}
				boxHeight := maxVisible + 2 // Add minimal padding for borders
				fullWidthStyle := logStreamBoxStyle.Copy().Width(boxWidth).Height(boxHeight)
				sections = append(sections, fullWidthStyle.Render(logContentStr))

				// Status
				scrollStatus := ""
				if tail.AutoScroll {
					scrollStatus = " (auto-scrolling)"
				} else {
					scrollStatus = fmt.Sprintf(" (line %d-%d of %d)", start+1, end, len(wrappedLogs))
				}
				sections = append(sections, statusStyle.Render("✅ Active"+scrollStatus))
			}
		}
	} else {
		sections = append(sections, titleStyle.Render(fmt.Sprintf("Log Streams for: %s", currentGroup)))

		// Status for streams
		if m.loadingStreams {
			sections = append(sections, statusStyle.Render(m.spinner.View()+" Loading log streams..."))
		} else if streams, exists := m.logStreams[currentGroup]; exists {
			if len(streams) == 0 {
				sections = append(sections, statusStyle.Render("No log streams found for this log group"))
			} else {
				// Log streams box - full width with padding
				var streamContent []string
				maxVisible := m.calculateMaxVisible()
				start := m.streamScrollOffset
				end := start + maxVisible
				if end > len(streams) {
					end = len(streams)
				}

				// Add visible log streams
				for i := start; i < end; i++ {
					stream := streams[i]
					prefix := fmt.Sprintf("%d. ", i+1)

					if i == m.streamSelectedIdx {
						// Highlight selected item
						streamContent = append(streamContent, highlightStyle.Render("▶ "+prefix+stream))
					} else {
						streamContent = append(streamContent, "  "+prefix+stream)
					}
				}

				// Add padding to fill the box height
				for len(streamContent) < maxVisible {
					streamContent = append(streamContent, "")
				}

				// Create the box with content - full width and fixed height
				streamContentStr := strings.Join(streamContent, "\n")
				boxWidth := m.terminalWidth - 8 // Account for padding and borders
				if boxWidth < 40 {
					boxWidth = 40 // Minimum width
				}
				boxHeight := maxVisible + 2 // Add minimal padding for borders
				fullWidthStyle := logStreamBoxStyle.Copy().Width(boxWidth).Height(boxHeight)
				sections = append(sections, fullWidthStyle.Render(streamContentStr))

				// Stream status
				currentPos := fmt.Sprintf("Stream %d of %d", m.streamSelectedIdx+1, len(streams))
				sections = append(sections, statusStyle.Render("✅ "+currentPos))
			}
		} else if m.statusMsg != "" && strings.Contains(m.statusMsg, "Error") {
			sections = append(sections, errorStyle.Render("❌ "+m.statusMsg))
		}
	}

	// Compact help text with active tailing status
	if len(m.pinnedGroups) > 0 {
		// Count active tails for compact display
		activeTailCount := 0
		for _, isTailing := range m.streamTailingModes {
			if isTailing {
				activeTailCount++
			}
		}

		var helpText string
		if m.streamTailingModes[m.selectedPinnedTab] {
			tailStatus := ""
			if activeTailCount > 1 {
				tailStatus = fmt.Sprintf(" • %d🔴 active", activeTailCount)
			}
			helpText = fmt.Sprintf("↑/↓ scroll • home/end navigate • 1-5 switch%s • esc stop • ctrl+c/q quit", tailStatus)
		} else {
			numberKeys := ""
			for i := 0; i < len(m.pinnedGroups); i++ {
				if i > 0 {
					numberKeys += "/"
				}
				numberKeys += strconv.Itoa(i + 1)
			}
			tailStatus := ""
			if activeTailCount > 0 {
				tailStatus = fmt.Sprintf(" • %d🔴 active", activeTailCount)
			}
			helpText = fmt.Sprintf("%s switch • ↑/↓ navigate • enter tail%s • ctrl+r refresh • tab back • ctrl+c/q quit", numberKeys, tailStatus)
		}
		sections = append(sections, statusStyle.Render(helpText))
	}

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func main() {
	m := initialModel()
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v", err)
		os.Exit(1)
	}
}
