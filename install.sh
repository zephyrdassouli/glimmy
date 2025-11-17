#!/bin/sh
# Glimmy Installation Script for Alpine Linux
# This script installs Glimmy and all required dependencies on Alpine Linux

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Configuration
GLIMMY_USER="glimmy"
GLIMMY_GROUP="glimmy"
GLIMMY_REPO="https://github.com/zephyrdassouli/glimmy.git"
GLIMMY_BRANCH="main2"
INSTALL_DIR="/usr/local/bin"
CONFIG_DIR="/etc/glimmy"
DATA_DIR="/var/lib/glimmy"
LOG_DIR="/var/log/glimmy"
RUN_DIR="/run/glimmy"
TEMP_BUILD_DIR="/tmp/glimmy-build"

# Utility functions
log_info() {
    printf "${GREEN}[INFO]${NC} %s\n" "$*"
}

log_error() {
    printf "${RED}[ERROR]${NC} %s\n" "$*" >&2
}

log_warn() {
    printf "${YELLOW}[WARN]${NC} %s\n" "$*"
}

log_step() {
    printf "${BLUE}==>${NC} %s\n" "$*"
}

# Check if script is run as root
check_root() {
    if [ "$(id -u)" -ne 0 ]; then
        log_error "This script must be run as root"
        log_info "Please run: sudo sh install.sh"
        exit 1
    fi
}

# Detect Alpine Linux
check_alpine() {
    if [ ! -f /etc/os-release ]; then
        log_error "Cannot detect operating system"
        exit 1
    fi

    if ! grep -q "Alpine" /etc/os-release; then
        log_error "This script requires Alpine Linux"
        log_info "Current OS: $(grep PRETTY_NAME /etc/os-release | cut -d= -f2)"
        exit 1
    fi

    ALPINE_VERSION=$(grep VERSION_ID /etc/os-release | cut -d= -f2 | tr -d '"')
    log_info "Detected Alpine Linux $ALPINE_VERSION"
}

# Enable community and testing repositories
enable_community_repo() {
    log_step "Checking repositories..."
    
    if ! grep -q "^[^#].*community" /etc/apk/repositories; then
        log_info "Enabling community repository..."
        ALPINE_MINOR=$(echo "$ALPINE_VERSION" | cut -d. -f1,2)
        echo "https://dl-cdn.alpinelinux.org/alpine/v${ALPINE_MINOR}/community" >> /etc/apk/repositories
        log_info "Community repository enabled"
    else
        log_info "Community repository already enabled"
    fi
    
    # Enable testing repository for kmscon
    if ! grep -q "^[^#].*testing" /etc/apk/repositories; then
        log_info "Enabling testing repository for kmscon..."
        echo "https://dl-cdn.alpinelinux.org/alpine/edge/testing" >> /etc/apk/repositories
        log_info "Testing repository enabled"
    else
        log_info "Testing repository already enabled"
    fi
}

# Update package repositories
update_repos() {
    log_step "Updating package repositories..."
    if apk update; then
        log_info "Package repositories updated successfully"
    else
        log_error "Failed to update package repositories"
        exit 1
    fi
}

# Install required packages
install_packages() {
    log_step "Installing dependencies..."
    
    PACKAGES="go git containerd nerdctl curl make gcc musl-dev openrc kmscon font-jetbrains-mono-nerd font-noto font-noto-cjk font-noto-emoji util-linux-misc iproute2 ethtool wireless-tools networkmanager wpa_supplicant"
    
    log_info "Installing: $PACKAGES"
    if apk add $PACKAGES; then
        log_info "All dependencies installed successfully"

    else
        log_error "Failed to install dependencies"
        exit 1
    fi
}

# Create system user and group
setup_user() {
    log_step "Setting up system user..."
    
    # Create group if it doesn't exist
    if ! getent group "$GLIMMY_GROUP" >/dev/null 2>&1; then
        addgroup -S "$GLIMMY_GROUP"
        log_info "Created group: $GLIMMY_GROUP"
    else
        log_warn "Group $GLIMMY_GROUP already exists"
    fi
    
    # Create user if it doesn't exist
    if ! id "$GLIMMY_USER" >/dev/null 2>&1; then
        adduser -S -D -H -s /sbin/nologin -G "$GLIMMY_GROUP" -g "Glimmy Service" "$GLIMMY_USER"
        log_info "Created user: $GLIMMY_USER"
    else
        log_warn "User $GLIMMY_USER already exists"
    fi
    
    # Add user to containerd group for container access
    if getent group containerd >/dev/null 2>&1; then
        addgroup "$GLIMMY_USER" containerd 2>/dev/null || true
        log_info "Added $GLIMMY_USER to containerd group"
    fi
}

# Create necessary directories
setup_directories() {
    log_step "Creating directories..."
    
    mkdir -p "$CONFIG_DIR" "$DATA_DIR" "$LOG_DIR" "$RUN_DIR"
    
    # Set ownership
    chown "$GLIMMY_USER:$GLIMMY_GROUP" "$DATA_DIR" "$LOG_DIR" "$RUN_DIR"
    chown root:root "$CONFIG_DIR"
    
    # Set permissions
    chmod 755 "$CONFIG_DIR"
    chmod 750 "$DATA_DIR" "$LOG_DIR" "$RUN_DIR"
    
    log_info "Created directories:"
    log_info "  Config: $CONFIG_DIR"
    log_info "  Data:   $DATA_DIR"
    log_info "  Logs:   $LOG_DIR"
    log_info "  Run:    $RUN_DIR"
}

# Clone Glimmy repository
clone_repo() {
    log_step "Cloning Glimmy repository..."
    
    # Remove old build directory if it exists
    if [ -d "$TEMP_BUILD_DIR" ]; then
        log_warn "Removing old build directory..."
        rm -rf "$TEMP_BUILD_DIR"
    fi
    
    # Clone repository
    if git clone -b "$GLIMMY_BRANCH" "$GLIMMY_REPO" "$TEMP_BUILD_DIR"; then
        log_info "Repository cloned successfully"
    else
        log_error "Failed to clone repository"
        exit 1
    fi
}

# Build Glimmy from source
build_glimmy() {
    log_step "Building Glimmy from source..."
    
    cd "$TEMP_BUILD_DIR"
    
    # Build using Makefile
    if make build; then
        log_info "Build completed successfully"
    else
        log_error "Build failed"
        exit 1
    fi
    
    # Verify binary exists
    if [ ! -f "./bin/glimmy" ]; then
        log_error "Binary not found after build"
        exit 1
    fi
}

# Install Glimmy binary
install_binary() {
    log_step "Installing Glimmy binary..."
    
    # Copy binary to install directory
    if cp "$TEMP_BUILD_DIR/bin/glimmy" "$INSTALL_DIR/glimmy"; then
        chmod 755 "$INSTALL_DIR/glimmy"
        log_info "Binary installed to $INSTALL_DIR/glimmy"
    else
        log_error "Failed to install binary"
        exit 1
    fi
    
    # Copy default configuration
    if [ -f "$TEMP_BUILD_DIR/configs/config.yaml" ]; then
        if [ ! -f "$CONFIG_DIR/config.yaml" ]; then
            cp "$TEMP_BUILD_DIR/configs/config.yaml" "$CONFIG_DIR/config.yaml"
            # Update templates_dir to point to installed location (absolute path)
            sed -i "s|templates_dir: \"./templates\"|templates_dir: \"$CONFIG_DIR/templates\"|" "$CONFIG_DIR/config.yaml"
            # Update data_dir to absolute path
            sed -i "s|data_dir: \"./data\"|data_dir: \"$DATA_DIR\"|" "$CONFIG_DIR/config.yaml"
            # Update logs_dir to absolute path
            sed -i "s|logs_dir: \"./logs\"|logs_dir: \"$LOG_DIR\"|" "$CONFIG_DIR/config.yaml"
            chmod 644 "$CONFIG_DIR/config.yaml"
            log_info "Installed default configuration to $CONFIG_DIR/config.yaml"
        else
            log_warn "Configuration already exists at $CONFIG_DIR/config.yaml"
        fi
    fi
    
    # Create symlink for Glimmy to find config (it looks for configs/config.yaml relative to cwd)
    mkdir -p /root/configs
    if [ ! -L /root/configs/config.yaml ]; then
        ln -sf "$CONFIG_DIR/config.yaml" /root/configs/config.yaml
        log_info "Created symlink /root/configs/config.yaml -> $CONFIG_DIR/config.yaml"
    fi
    
    # Copy templates directory
    if [ -d "$TEMP_BUILD_DIR/templates" ]; then
        mkdir -p "$CONFIG_DIR/templates"
        
        # Copy all yaml files from templates directory
        for template_file in "$TEMP_BUILD_DIR/templates/"*.yaml; do
            if [ -f "$template_file" ]; then
                cp "$template_file" "$CONFIG_DIR/templates/"
                chmod 644 "$CONFIG_DIR/templates/$(basename "$template_file")"
            fi
        done
        
        TEMPLATE_COUNT=$(ls -1 "$CONFIG_DIR/templates/"*.yaml 2>/dev/null | wc -l)
        if [ "$TEMPLATE_COUNT" -gt 0 ]; then
            log_info "Installed $TEMPLATE_COUNT service templates to $CONFIG_DIR/templates/"
        else
            log_warn "No template files found in $TEMP_BUILD_DIR/templates/"
        fi
    fi
}

# Configure kmscon
setup_kmscon() {
    log_step "Configuring kmscon..."
    
    # Detect current keyboard layout from Alpine
    CURRENT_LAYOUT="us"
    if [ -f /etc/conf.d/loadkmap ]; then
        # Extract layout from loadkmap config if it exists
        KEYMAP_FILE=$(grep -E '^KEYMAP=' /etc/conf.d/loadkmap 2>/dev/null | cut -d= -f2 | tr -d '"' || echo "")
        if [ -n "$KEYMAP_FILE" ]; then
            # Extract layout name from keymap filename (e.g., fr-latin1 -> fr)
            CURRENT_LAYOUT=$(basename "$KEYMAP_FILE" .bmap.gz | cut -d- -f1)
            log_info "Detected keyboard layout: $CURRENT_LAYOUT"
        fi
    fi
    
    # Create kmscon config directory
    mkdir -p /etc/kmscon
    
    # Configure kmscon with JetBrains Mono Nerd Font and detected keyboard layout
    cat > /etc/kmscon/kmscon.conf << EOF
# Kmscon configuration for Glimmy
font-name=JetBrainsMono Nerd Font Mono
font-size=12
palette-background=38,38,38
xkb-layout=$CURRENT_LAYOUT
EOF
    
    log_info "Configured kmscon with JetBrains Mono Nerd Font, CJK, and Emoji support for $CURRENT_LAYOUT keyboard layout"
}

# Setup auto-launch on root login
setup_autostart() {
    log_step "Setting up auto-launch on root login..."
    
    # Add to root's profile to auto-launch Glimmy on login
    PROFILE_FILE="/root/.profile"
    
    # Create profile if it doesn't exist
    if [ ! -f "$PROFILE_FILE" ]; then
        touch "$PROFILE_FILE"
    fi
    
    # Check if Glimmy auto-launch is already configured
    if ! grep -q "# Glimmy auto-launch" "$PROFILE_FILE"; then
        cat >> "$PROFILE_FILE" << 'EOF'


# Glimmy auto-launch
if [ -t 0 ] && [ -z "$GLIMMY_NO_AUTO" ]; then
    exec glimmy
fi
EOF
        log_info "Added UTF-8 locale configuration and Glimmy auto-launch to root's profile"
        log_info "Set GLIMMY_NO_AUTO=1 to disable auto-launch"
    else
        log_warn "Glimmy auto-launch already configured in $PROFILE_FILE"
    fi
}

# Enable and start services
enable_services() {
    log_step "Enabling services..."
    
    # Enable containerd
    if ! rc-status default | grep -q containerd; then
        rc-update add containerd default
        log_info "Enabled containerd service"
    else
        log_info "Containerd service already enabled"
    fi
    
    # Start containerd if not running
    if ! rc-service containerd status >/dev/null 2>&1; then
        rc-service containerd start
        log_info "Started containerd service"
    else
        log_info "Containerd service already running"
    fi
    
    # Enable NetworkManager for WiFi management
    if ! rc-status default | grep -q networkmanager; then
        rc-update add networkmanager default
        log_info "Enabled NetworkManager service"
    else
        log_info "NetworkManager service already enabled"
    fi
    
    # Start NetworkManager if not running
    if ! rc-service networkmanager status >/dev/null 2>&1; then
        rc-service networkmanager start
        log_info "Started NetworkManager service"
    else
        log_info "NetworkManager service already running"
    fi
    
    # Enable kmscon on tty1
    if [ -f /etc/inittab ]; then
        # Backup original inittab
        if [ ! -f /etc/inittab.bak ]; then
            cp /etc/inittab /etc/inittab.bak
            log_info "Backed up /etc/inittab"
        fi
        
        # Replace agetty on tty1 with kmscon with UTF-8 locale support
        sed -i 's|^tty1::.*|tty1::respawn:/usr/bin/kmscon --vt=tty1 --seats=seat0 --no-switchvt --login -- /bin/login -f root|g' /etc/inittab
        log_info "Configured kmscon on tty1 with auto-login, UTF-8 locale, and custom background color"
        log_info "System will use kmscon with JetBrains Mono Nerd Font and Unicode support on next boot"
    fi
}

# Cleanup build directory but preserve git repo for version checking
cleanup() {
    log_step "Cleaning up..."
    
    # Move the git repository to /usr/local/src/glimmy for future version checks
    REPO_DIR="/usr/local/src/glimmy"
    if [ -d "$TEMP_BUILD_DIR/.git" ]; then
        mkdir -p /usr/local/src
        rm -rf "$REPO_DIR"
        mv "$TEMP_BUILD_DIR" "$REPO_DIR"
        log_info "Preserved git repository at $REPO_DIR for version checking"
    elif [ -d "$TEMP_BUILD_DIR" ]; then
        rm -rf "$TEMP_BUILD_DIR"
        log_info "Removed temporary build directory"
    fi
}

# Verify installation
verify_installation() {
    log_step "Verifying installation..."
    
    # Check if binary exists and is executable
    if [ -x "$INSTALL_DIR/glimmy" ]; then
        log_info "Binary is installed and executable"
    else
        log_error "Binary verification failed"
        exit 1
    fi
    
    # Check file type
    BINARY_TYPE=$(file "$INSTALL_DIR/glimmy" 2>/dev/null || echo "unknown")
    log_info "Binary type: $BINARY_TYPE"
    
    log_info "Installation verified successfully"
}

# Print post-installation message
print_success() {
    echo ""
    log_info "=========================================="
    log_info "      Glimmy Installation Complete!       "
    log_info "=========================================="
    echo ""
    log_info "Next steps:"
    echo "  1. Reboot to start kmscon with JetBrains Mono Nerd Font"
    echo "  2. Or run directly:          glimmy"
    echo "  3. To disable auto-launch:   export GLIMMY_NO_AUTO=1"
    echo ""
    log_info "Configuration files:"
    echo "  Config:    $CONFIG_DIR/config.yaml"
    echo "  Templates: $CONFIG_DIR/templates/"
    echo "  Kmscon:    /etc/kmscon/kmscon.conf"
    echo ""
    log_info "Glimmy will automatically launch in kmscon on tty1."
    log_info "Kmscon is configured with JetBrains Mono Nerd Font."
    log_info "To prevent auto-launch, set: export GLIMMY_NO_AUTO=1"
    echo ""
}

# Main installation flow
main() {
    echo ""
    log_info "  ________.__  .__                        "                
    log_info " /  _____/|  | |__| _____   _____ ___.__. "
    log_info "/   \  ___|  | |  |/     \ /     <   |  | "
    log_info "\    \_\  \  |_|  |  Y Y  \  Y Y  \___  | "
    log_info " \______  /____/__|__|_|  /__|_|  / ____| "
    log_info "        \/              \/      \/\/      "
    log_info "╔════════════════════════════════════════╗"
    log_info "║       Installer for Alpine Linux       ║"
    log_info "╚════════════════════════════════════════╝"
    echo ""
    
    check_root
    check_alpine
    enable_community_repo
    update_repos
    install_packages
    setup_user
    setup_directories
    clone_repo
    build_glimmy
    install_binary
    setup_kmscon
    setup_autostart
    enable_services
    cleanup
    verify_installation
    print_success
}

# Run main function
main "$@"
