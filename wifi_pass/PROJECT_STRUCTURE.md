// Project Structure Summary

wifi-manager/
├── cmd/                    # Cobra CLI commands
│   ├── root.go            # Root command and app configuration
│   ├── current.go         # Current Wi-Fi connection details
│   ├── all.go             # Interactive TUI table interface
│   ├── info.go            # Pass, SSID, and QR commands
│   ├── manage.go          # Delete, connect, export, list commands
│   └── version.go         # Version information
├── core/                  # Core Wi-Fi functionality
│   ├── wifi.go            # Wi-Fi profile management functions
│   └── qr.go              # QR code generation utilities
├── tui/                   # Bubble Tea TUI interface
│   └── model.go           # Interactive table model with search/filter
├── main.go                # Application entry point
├── go.mod                 # Go module dependencies
├── go.sum                 # Dependency checksums
├── README.md              # Comprehensive documentation
├── wifi.exe               # Compiled binary
└── windows_pass.go.old    # Backup of original implementation

Key Features Implemented:
✅ Modular architecture with separate packages
✅ Cobra CLI with comprehensive command structure
✅ Interactive Bubble Tea TUI with table interface
✅ Search functionality (:s command)
✅ QR code generation and display
✅ Profile management (delete, connect, export)
✅ Beautiful styling with Lipgloss
✅ Real-time current connection status
✅ Error handling and user feedback
✅ Export to JSON functionality
✅ Admin privilege detection
✅ Comprehensive help system

TUI Controls:
- Navigation: ↑/↓ arrow keys
- Enter: Show QR code for selected profile
- s: Enter search mode
- d: Delete selected profile  
- c: Connect to selected profile
- e: Export profiles to JSON
- r: Refresh profiles list
- Esc: Return to table view
- q: Quit application

CLI Commands:
- wifi                     # Show current Wi-Fi with QR
- wifi current            # Current connection details
- wifi all                # Interactive TUI table
- wifi pass [ssid]        # Show password
- wifi ssid               # Show current SSID
- wifi qr [ssid]          # Generate QR code
- wifi list               # List all profiles
- wifi connect <ssid>     # Connect to network
- wifi delete <ssid>      # Delete profile
- wifi export [path]      # Export profiles
- wifi version            # Show version info
