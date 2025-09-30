# CloudWatch Logs Tailer

A beautiful Terminal User Interface (TUI) for easily tailing AWS CloudWatch logs using Go, Bubbletea, and Charm CLI libraries.
COMPLETELY AI GENERATED.

## Features

- 🔍 **Smart Search**: Beautiful search bar with real-time filtering of log groups
- 💾 **Intelligent Caching**: Automatically caches log groups in `~/.cwlogs` for faster startup
- 🔄 **Manual Refresh**: Refresh log groups on demand with Ctrl+R
- ⚡ **Fast Startup**: Uses cached data when available, only fetches on first run or manual refresh
- 📌 **Pin Groups**: Pin up to 5 important log groups for quick access
- 📑 **Tab Navigation**: Switch between Log Groups and Log Streams tabs
- 🌊 **Log Streams**: View the latest 10 log streams for each pinned group
- 🎨 **Beautiful UI**: Modern, colorful interface built with Charm's Lipgloss styling

## Prerequisites

- Go 1.25.0 or later
- AWS CLI configured with appropriate credentials
- AWS IAM permissions for CloudWatch Logs:
  - `logs:DescribeLogGroups`
  - `logs:DescribeLogStreams` (for future features)
  - `logs:GetLogEvents` (for future features)

## Installation

### Download Pre-built Binaries (Recommended)

Download the latest release for your platform from the [Releases page](../../releases):

**Windows:**
- Download `cwlogs-X.Y.Z-windows-x64.zip` for 64-bit Windows
- Download `cwlogs-X.Y.Z-windows-x86.zip` for 32-bit Windows
- Extract and run `cwlogs.exe`

**macOS:**
- Download `cwlogs-X.Y.Z-darwin-arm64.tar.gz` for Apple Silicon Macs (M1/M2/M3)
- Download `cwlogs-X.Y.Z-darwin-x64.tar.gz` for Intel Macs
- Extract: `tar -xzf cwlogs-*.tar.gz`
- Make executable: `chmod +x cwlogs`
- Run: `./cwlogs`

**Linux:**
- Download `cwlogs-X.Y.Z-linux-x64.tar.gz` for 64-bit Linux
- Download `cwlogs-X.Y.Z-linux-x86.tar.gz` for 32-bit Linux
- Extract: `tar -xzf cwlogs-*.tar.gz`
- Make executable: `chmod +x cwlogs`
- Run: `./cwlogs`

### Build from Source

1. Clone or download this repository
2. Navigate to the project directory
3. Install dependencies:
   ```bash
   go mod tidy
   ```
4. Build and run:
   ```bash
   go run main.go
   ```

## Usage

### Keyboard Shortcuts

#### Log Groups Tab
- **Search**: Type to filter log groups by name
- **↑/↓**: Navigate through filtered log groups
- **Ctrl+P**: Pin/unpin the selected log group (max 5)
- **Enter**: Select a log group (feature coming soon)
- **Tab**: Switch to Log Streams tab (if groups are pinned)
- **Ctrl+R**: Refresh log groups (fetches latest from AWS)

#### Log Streams Tab
- **1-5**: Switch between pinned log groups
- **↑/↓**: Navigate through log streams
- **Tab**: Switch back to Log Groups tab
- **Ctrl+R**: Refresh log streams for current group

#### Global Controls
- **Ctrl+C** or **Q**: Quit the application

### First Run

On the first run, the application will:
1. Load your AWS configuration
2. Fetch all available CloudWatch log groups
3. Cache them in `~/.cwlogs/log_groups.json`
4. Enable the search functionality
5. Start in the Log Groups tab

### Subsequent Runs

The application will:
1. Quickly load cached log groups from `~/.cwlogs/`
2. Load any previously pinned groups
3. Immediately enable search functionality
4. Allow you to manually refresh if needed

## Configuration

The application uses your default AWS configuration. Make sure you have:

1. AWS credentials configured via:
   - AWS CLI (`aws configure`)
   - Environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`)
   - IAM roles (if running on EC2)
   - AWS SSO

2. Default region set in your AWS configuration

## Cache Directory

The application stores data in `~/.cwlogs/`:
- `log_groups.json`: Cached list of all log groups
- `pinned_groups.json`: Your pinned log groups (up to 5)

You can safely delete these files to force a fresh fetch on the next run.

## Working with Pinned Groups

1. **Pin Groups**: Navigate to a log group and press Ctrl+P to pin it
2. **Switch Tabs**: Press Tab to go to the Log Streams view
3. **Navigate Streams**: Use number keys 1-5 to switch between pinned groups
4. **View Streams**: See the latest 10 log streams for each pinned group
5. **Unpin Groups**: Go back to Log Groups tab and press Ctrl+P on a pinned group

## Troubleshooting

### "Failed to load AWS config" error
- Ensure AWS CLI is installed and configured
- Check that your credentials have the necessary permissions
- Verify your default region is set

### "Failed to describe log groups" error
- Check your IAM permissions for CloudWatch Logs
- Ensure you're in the correct AWS region
- Verify your credentials are valid and not expired

### Empty log groups list
- You might not have any CloudWatch log groups in your current region
- Try switching regions in your AWS configuration
- Check if you have the correct permissions

## Future Features

- Real-time log tailing from selected streams
- Log content viewing and filtering
- Export functionality
- Custom time range selection
- Multi-stream monitoring
- Log search within streams

## Contributing

Feel free to submit issues, feature requests, or pull requests!

## License

MIT License - see LICENSE file for details
