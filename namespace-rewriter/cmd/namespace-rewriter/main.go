package main

import (
	"os"
	"runtime"

	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"namespace-rewriter/internal/config"
	"namespace-rewriter/internal/processor"
)

// AppBuilder encapsulates configuration for the application.
type AppBuilder struct {
	configFile    string
	rootDir       string
	searchString  string
	replaceString string
	logPath       string
	verbose       bool
}

// NewAppBuilder returns a new AppBuilder instance.
func NewAppBuilder() *AppBuilder {
	return &AppBuilder{}
}

// WithConfigFile sets the YAML config file path.
func (b *AppBuilder) WithConfigFile(path string) *AppBuilder {
	b.configFile = path
	return b
}

// WithRootDir sets the root directory.
func (b *AppBuilder) WithRootDir(dir string) *AppBuilder {
	b.rootDir = dir
	return b
}

// WithSearchString sets the search string.
func (b *AppBuilder) WithSearchString(s string) *AppBuilder {
	b.searchString = s
	return b
}

// WithReplaceString sets the string to replace with.
func (b *AppBuilder) WithReplaceString(s string) *AppBuilder {
	b.replaceString = s
	return b
}

// WithLogPath sets the custom log path.
func (b *AppBuilder) WithLogPath(path string) *AppBuilder {
	b.logPath = path
	return b
}

// WithVerbose sets the verbose flag.
func (b *AppBuilder) WithVerbose(v bool) *AppBuilder {
	b.verbose = v
	return b
}

// Build creates and returns a cobra.Command for the application.
func (b *AppBuilder) Build() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "namespace-rewriter",
		Short: "A tool to replace namespace strings in files",
		Run: func(cmd *cobra.Command, args []string) {
			// Load configuration from YAML if specified.
			if b.configFile != "" {
				cfg, err := config.LoadConfig(b.configFile)
				if err != nil {
					os.Stderr.WriteString("Error loading config: " + err.Error() + "\n")
					return
				}
				b.WithRootDir(cfg.RootDir).
					WithSearchString(cfg.SearchString).
					WithReplaceString(cfg.ReplaceString).
					WithLogPath(cfg.LogPath).
					WithVerbose(cfg.Verbose)
			}

			if b.rootDir == "" || b.searchString == "" || b.replaceString == "" {
				os.Stderr.WriteString("Please provide rootDir, searchString, and replaceString.\n")
				return
			}

			// Set a default log path when not in verbose (console-only) mode.
			if b.logPath == "" && !b.verbose {
				if runtime.GOOS == "windows" {
					b.logPath = "C:\\logs\\namespace-rewriter.log"
				} else {
					b.logPath = "/var/log/namespace-rewriter.log"
				}
			}

			// Configure logger based on the verbose flag.
			var logger *zap.Logger
			var err error
			if b.verbose {
				logger, err = zap.NewDevelopment()
			} else {
				zapCfg := zap.NewProductionConfig()
				zapCfg.OutputPaths = []string{b.logPath}
				zapCfg.ErrorOutputPaths = []string{b.logPath}
				logger, err = zapCfg.Build()
			}
			if err != nil {
				os.Stderr.WriteString("Failed to initialize logger: " + err.Error() + "\n")
				return
			}
			defer logger.Sync()

			logger.Info("Starting namespace-rewriter",
				zap.String("rootDir", b.rootDir),
				zap.String("searchString", b.searchString),
				zap.String("replaceString", b.replaceString))

			// Create and run the processor.
			p := processor.NewProcessor(b.rootDir, b.searchString, b.replaceString, logger)
			if err := p.Process(); err != nil {
				logger.Error("Error processing files", zap.Error(err))
			}
		},
	}

	// Define command flags.
	cmd.Flags().StringVar(&b.configFile, "config", "", "Path to the YAML configuration file")
	cmd.Flags().StringVar(&b.rootDir, "rootDir", "", "Root directory to search files")
	cmd.Flags().StringVar(&b.searchString, "searchString", "", "String to search for")
	cmd.Flags().StringVar(&b.replaceString, "replaceString", "", "String to replace with")
	cmd.Flags().StringVar(&b.logPath, "logPath", "", "Custom path for the log file")
	cmd.Flags().BoolVar(&b.verbose, "verbose", false, "Enable verbose logging to console (without file sink)")

	return cmd
}

func main() {
	// Build and execute the CLI command.
	appCmd := NewAppBuilder().Build()
	if err := appCmd.Execute(); err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
}
