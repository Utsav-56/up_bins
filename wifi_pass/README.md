# 📡 Wi-Fi Password Manager

A modern, feature-rich CLI tool for managing Wi-Fi passwords on Windows with an interactive TUI interface and QR code generation.

## ✨ Features

- 🔍 **Interactive Table Interface** - Browse all Wi-Fi profiles with search functionality
- 🔗 **QR Code Generation** - Generate QR codes for easy Wi-Fi sharing
- 🎯 **Profile Management** - Connect, delete, and export Wi-Fi profiles
- 💾 **Export Options** - Export profiles to JSON or netsh format
- 🔄 **Real-time Updates** - See current connection status
- 🎨 **Beautiful TUI** - Modern terminal interface with colors and stylingkv

## 🚀 Installation

### Prerequisites

- Windows 10/11
- Go 1.21+ (for building from source)
- Administrator privileges (for accessing passwords)

### Build from Source

```bash
git clone <repository-url>
cd wifi-pass
go mod tidy
go build -o wifi.exe .
```

## 📖 Usage

### Basic Commands

```bash
# Show current Wi-Fi details (default action)
wifi

# Show current Wi-Fi connection details
wifi current

# Show only current SSID
wifi ssid

# Show only password for current network
wifi pass

# Show only password for specific network
wifi pass "Network Name"

# Generate QR code for current network
wifi qr

# Generate QR code for specific network
wifi qr "Network Name"
```

### Interactive TUI Mode

```bash
# Launch interactive table interface
wifi all
```

#### TUI Controls:

- **↑/↓** - Navigate through Wi-Fi profiles
- **Enter** - Show QR code for selected profile
- **s** - Search profiles (type to filter)
- **d** - Delete selected profile
- **c** - Connect to selected profile
- **e** - Export profiles to JSON
- **r** - Refresh profiles list
- **Esc** - Return to table view (from QR/search mode)
- **q** - Quit application

#### TUI Features:

- 🔍 **Search Mode** (`:s`) - Filter profiles by SSID or security type
- 🔗 **QR Code View** - Interactive QR code display for easy sharing
- 💾 **Export Dialog** (`:e`) - Export all profiles to custom filename
- 🗑️ **Delete Confirmation** (`:d`) - Remove profiles with confirmation
- 🔄 **Auto Connect** (`:c`) - Attempt to connect to selected network

### Management Commands

```bash
# List all saved Wi-Fi profiles
wifi list

# Connect to a specific network
wifi connect "Network Name"

# Delete a Wi-Fi profile
wifi delete "Network Name"

# Export profiles to folder (netsh format)
wifi export ./backup

# Export profiles to JSON file
wifi export ./backup --json
```

### Help and Information

```bash
# Show help
wifi --help

# Show help for specific command
wifi qr --help

# Show version
wifi --version
```

## 🎯 Use Cases

### 📱 **Quick Wi-Fi Sharing**

```bash
wifi qr  # Generate QR code for guests
```

### 🔍 **Profile Discovery**

```bash
wifi all  # Browse all networks with search
```

### 💾 **Backup Management**

```bash
wifi export ./backup --json  # Backup all profiles
wifi list > networks.txt      # Quick profile list
```

### 🔧 **Network Troubleshooting**

```bash
wifi current                  # Check current connection
wifi connect "5G-Network"     # Switch networks
wifi delete "Old-Network"     # Clean up profiles
```

## 🎨 TUI Interface

The interactive table provides a beautiful, modern interface with:

- **Color-coded Status** - See which network is currently connected
- **Security Information** - View security type for each profile
- **Password Display** - Show passwords with admin privileges
- **Live Updates** - Real-time connection status
- **Responsive Design** - Adapts to terminal size

### Example Table View:

```
📡 Wi-Fi Password Manager

┌─────────────────────────────────────────────────────────────────────┐
│ SSID              │ Password     │ Security        │ Status      │
├─────────────────────────────────────────────────────────────────────┤
│ Home-WiFi-5G      │ mypassword   │ WPA2-Personal   │ Connected   │
│ Guest-Network     │ guest123     │ WPA2-Personal   │             │
│ Office-WiFi       │ [Empty]      │ WPA2-Enterprise │             │
└─────────────────────────────────────────────────────────────────────┘

Controls: ↑/↓ navigate • Enter: QR code • s: search • d: delete • c: connect • e: export • r: refresh • q: quit
```

## 🔧 Technical Details

### Architecture

- **Core Module** (`core/`) - Wi-Fi management functions
- **TUI Module** (`tui/`) - Bubble Tea interface
- **CMD Module** (`cmd/`) - Cobra CLI commands
- **Main** - Application entry point

### Dependencies

- **Cobra** - CLI framework
- **Bubble Tea** - TUI framework
- **Lipgloss** - Terminal styling
- **Bubble Table** - Table component
- **QR Code** - QR code generation

### Windows Integration

Uses PowerShell and `netsh` commands for:

- Profile enumeration
- Password retrieval
- Network management
- Export functionality

## 🛡️ Security Notes

- **Administrator Privileges**: Required to view Wi-Fi passwords
- **Local Only**: All data stays on your machine
- **No Network Calls**: Tool works completely offline
- **Password Handling**: Passwords are retrieved from Windows credential store

## 🐛 Troubleshooting

### Empty Passwords

```bash
# Run as Administrator to access passwords
# Right-click Command Prompt → "Run as administrator"
wifi current
```

### Profile Not Found

```bash
# Refresh profile list
wifi list

# Check exact spelling
wifi pass "Exact-SSID-Name"
```

### Connection Issues

```bash
# Check current status
wifi current

# Try manual connection
wifi connect "Network-Name"
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## 📄 License

MIT License - see LICENSE file for details

## 🙏 Acknowledgments

- Charm.sh team for Bubble Tea and Lipgloss
- Cobra CLI team for the excellent framework
- Go QR Code library contributors

---

**Made with ❤️ by Utsav-56 for Windows Wi-Fi management**
