![LogoHeader](.github/assets/header.png)

# **GLIMMY**

## Philosophy

Glimmy is an open-source, Linux-based operating system built for self-hosting. At its core lies a truly anti-consumerist philosophy designed to embody everything modern tech isn't: free, fun, and completely owned by you.

Big Tech companies generate substantial monthly recurring revenue through various hosted services that quietly accumulate on your credit card statement. With the recent surge in AI agents and cloud dependencies, these costs have skyrocketed as users increasingly rely on remotely hosted services driven by convenience and limited technical knowledge.

Glimmy breaks down these barriers by prioritizing beginner friendliness above all else. Built specifically for non technical users, it deliberately trades advanced capabilities for simplicity and speed. While it may not match the full feature set of specialized self-hosting distributions, it can make complex tasks accessible and quick to deploy.
Glimmy's goal is to serve as the perfect first step for anyone interested in reclaiming control over their digital services without getting lost in technical complexities.

Installation takes just 10 minutes using a usb stick on virtually any computer gathering dust in your home. It is minimal and efficient for smooth operation on aging hardware that other systems might struggle with.

Some typical services that you would wanna host include a cloud storage solution, an automation tool, an AI agent or an ad blocking software. Anyone can find a tool that they would want to self host.

Everyone has digital needs that could benefit from self-hosting whether it's privacy, cost savings, or simply the satisfaction of ownership. Glimmy removes the technical barriers that have kept these solutions out of reach of the average person.

## Features

- Launch different applications using a secure container
- Pre-configured service templates (Nextcloud, n8n, Pi-hole, ollama, etc.)
- Network management (WiFi, Ethernet)
- System monitoring and updates
- Self-updating capability
- A beautiful terminal user interface with animations and hidden features !

## Installation

### Alpine Linux (Recommended)
*This is the intended way of installing Gimmy for regular users*
To install Glimmy, you need to have a fresh install of Alpine Linux first

#### How to install Alpine Linux ?
Alpine Linux is a lightweight operating system. Here's how to install it on your computer using a USB drive. You'll need a USB stick (at least 1GB), a computer to prepare it, and the target computer for installation. This assumes basic computer skills.

You can find most information on how to install alpine linux on the wiki [here](https://wiki.alpinelinux.org/wiki/Installation).

To make the task easier, you can use the **`setup-alpine`** script.

After reboot, Alpine Linux is now installed!

*Tips: Back up your data first, as installation wipes the drive.*

#### Glimmy installation
Download and run the installer:

```bash
wget -qO- https://raw.githubusercontent.com/zephyrdassouli/glimmy/install.sh | sudo sh
```

This installs all dependencies, builds Glimmy from source, and configures auto-startup.

### Manual Installation (Advanced)

Prerequisites:
- Go 1.24+
- Linux environment
- containerd + nerdctl

```bash
git clone https://github.com/zephyrdassouli/glimmy.git
cd glimmy
make build
./bin/glimmy
```

## Project Structure

```
glimmy/
├── cmd/glimmy/         # Application entry point
├── internal/           # Private application code
│   ├── app/            # Core application logic
│   ├── config/         # Configuration management
│   ├── container/      # Container runtime (nerdctl/containerd)
│   ├── installer/      # Installation workflow
│   ├── network/        # Network management
│   ├── services/       # Service templates
│   ├── system/         # System operations
│   └── ui/             # TUI components (Bubble Tea)
├── pkg/                # Public API
├── configs/            # Default configuration
├── templates/          # Service templates (YAML)
└── bin/                # Build output
```

## Development

### Primary Roadmap
- [ ] Add tests - obtain a good coverage level
- [ ] Improve documentation
- [ ] Improve logs clarity
- [ ] Non-hardcoded templates library

### Getting Started

```bash
go mod download
make build
make test
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for detailed guidelines.

## Acknowledgements
- [Charmbracelet](https://charm.land/) for the amazing TUI framework
- [containerd](https://containerd.io/) and [nerdctl](https://github.com/containerd/nerdctl) for container management
- [Alpine Linux](https://alpinelinux.org/) for being a lightweight and efficient base OS

## License

[GPLv3](LICENSE)

## Screenshots
![Home Screen](.github/assets/screenshots/homescreen.png)
![Apps](.github/assets/screenshots/apps.png)
![Info](.github/assets/screenshots/info.png)

--- 

```
 -----------------
| Mhmmm Glimmy... |
 -----------------
        \
	      |\      _,,,---,,_
	ZZZzz /,`.-'`'    -.  ;-;;,_
	     |,4-  ) )-,_. ,\ (  `'-'
	    '---''(_/--'  `-'\_)
```