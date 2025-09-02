# 🎭 Telephone Game

**CAUTION**: This project is completely vibe coded.

A beautiful terminal user interface application built with Go, featuring interactive conversations powered by OpenAI's API and stunning TUI components.

## ✨ Features

- 🖥️ **Beautiful TUI**: Built with [BubbleTea](https://github.com/charmbracelet/bubbletea), [Lipgloss](https://github.com/charmbracelet/lipgloss), and [Harmonica](https://github.com/charmbracelet/harmonica)
- 🤖 **OpenAI Integration**: Ready-to-use OpenAI API client with the official [openai-go](https://github.com/openai/openai-go) library
- ⚙️ **CLI Framework**: Robust command-line interface powered by [Cobra](https://github.com/spf13/cobra)
- 🔧 **Configuration Management**: Flexible configuration with [Viper](https://github.com/spf13/viper)
- 🌊 **Smooth Animations**: Spring-based animations with Harmonica
- 🎨 **Themeable**: Customizable styling and themes
- 🛠️ **Developer Friendly**: Comprehensive linting, testing, and build tools

## 🚀 Quick Start

### Prerequisites

- Go 1.25.0 or later
- Git

### Installation

1. Clone the repository:
```bash
git clone https://github.com/netr/telephone-game.git
cd telephone-game
```

2. Set up the development environment:
```bash
make dev-setup
```

3. Build the application:
```bash
make build
```

4. Run the demo:
```bash
make demo
```

Or run directly:
```bash
go run . demo
```

## 🏗️ Project Structure

```
telephone-game/
├── cmd/                    # CLI commands
│   ├── root.go            # Root command and configuration
│   └── demo.go            # Demo command
├── internal/              # Private application code
│   ├── config/           # Configuration management
│   ├── tui/              # Terminal UI components
│   └── openai/           # OpenAI API client wrapper
├── pkg/                  # Public API packages
│   └── models/           # Data models
├── .golangci.yml         # Linting configuration
├── Makefile              # Build and development tasks
├── go.mod                # Go module definition
└── main.go               # Application entry point
```

## 🎮 Usage

### Commands

- `telephone-game demo` - Run the interactive TUI demo
- `telephone-game --help` - Show help information
- `telephone-game --version` - Show version information

### Configuration

The application supports configuration via:

1. **Configuration file**: `~/.telephone-game.yaml` or specify with `--config`
2. **Environment variables**: Prefixed with `TELEPHONE_`
3. **Command-line flags**

Example configuration file:
```yaml
openai:
  api_key: "your-openai-api-key"
  model: "gpt-4"
  max_tokens: 1000
  temperature: 0.7

tui:
  theme: "default"
  animation: true
  fps: 60

debug: false
```

### Environment Variables

- `TELEPHONE_OPENAI_API_KEY` - OpenAI API key
- `TELEPHONE_DEBUG` - Enable debug mode
- `TELEPHONE_TUI_ANIMATION` - Enable/disable animations

## 🛠️ Development

### Available Make Targets

```bash
make help           # Show all available targets
make dev-setup      # Set up development environment
make dev            # Quick development cycle (fmt, lint, test, run)
make build          # Build the binary
make test           # Run tests
make lint           # Run linter
make fmt            # Format code
make clean          # Clean build artifacts
```

### Development Workflow

1. **Set up environment**:
   ```bash
   make dev-setup
   ```

2. **Development cycle**:
   ```bash
   make dev  # Format, lint, test, and run
   ```

3. **Run specific tasks**:
   ```bash
   make lint     # Check code quality
   make test     # Run tests
   make coverage # Generate coverage report
   ```

### Code Quality

This project maintains high code quality standards:

- **Linting**: golangci-lint with comprehensive rules
- **Testing**: Unit tests with coverage reporting
- **Formatting**: Consistent code formatting with gofmt
- **Security**: Security scanning with gosec

## 🧪 Testing

Run the test suite:
```bash
make test
```

Generate coverage report:
```bash
make coverage
```

Run benchmarks:
```bash
make bench
```

## 🏗️ Building

### Local Build
```bash
make build
```

### Multi-platform Build
```bash
make build-all
```

### Release Build
```bash
make release
```

## 🐳 Docker

Build Docker image:
```bash
make docker-build
```

Run in container:
```bash
make docker-run
```

## 🎨 TUI Components

The application showcases various TUI components:

- **Interactive Models**: BubbleTea reactive programming
- **Styling**: Lipgloss for beautiful terminal styling
- **Animations**: Harmonica spring animations
- **Layouts**: Flexible layout system
- **Themes**: Customizable color schemes

### Demo Features

The demo command showcases:
- ✨ Animated spring effects
- 🎨 Beautiful styling with Lipgloss
- 🫧 Reactive UI updates
- ⌨️ Keyboard interaction
- 🌊 Smooth animations

## 🤖 OpenAI Integration

The application includes a ready-to-use OpenAI client:

```go
client := openai.NewClient("your-api-key", "gpt-4")
response, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
    Messages: []openai.Message{
        {Role: "user", Content: "Hello, world!"},
    },
})
```

## 📦 Dependencies

### Core Dependencies
- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Viper](https://github.com/spf13/viper) - Configuration management
- [BubbleTea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Styling library
- [Harmonica](https://github.com/charmbracelet/harmonica) - Animation library
- [OpenAI Go](https://github.com/openai/openai-go) - Official OpenAI client

### Development Dependencies
- golangci-lint - Comprehensive linting
- gosec - Security analysis

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Make your changes following the code quality standards
4. Run tests: `make test`
5. Run linter: `make lint`
6. Commit your changes: `git commit -m 'Add amazing feature'`
7. Push to the branch: `git push origin feature/amazing-feature`
8. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Charm](https://charm.sh/) for the amazing TUI libraries
- [OpenAI](https://openai.com/) for the powerful API
- [Cobra](https://cobra.dev/) and [Viper](https://github.com/spf13/viper) for excellent CLI tools
- The Go community for continuous inspiration

## 📞 Support

- 📝 [Issues](https://github.com/netr/telephone-game/issues) - Report bugs or request features
- 💬 [Discussions](https://github.com/netr/telephone-game/discussions) - Ask questions or share ideas

---

Built with ❤️ using Go and the amazing open-source community tools.
