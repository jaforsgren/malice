package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/johanforsgren/malice/internal/config"
	"github.com/johanforsgren/malice/internal/log"
	"github.com/johanforsgren/malice/internal/metrics"
	"github.com/johanforsgren/malice/internal/proxy"
	"github.com/johanforsgren/malice/internal/version"
	"github.com/spf13/cobra"
)

var logger = log.With(log.ComponentCLI)

var rootCmd = &cobra.Command{
	Use:   "malice",
	Short: "Failure injection CLI",
	Long:  `Malice is a production-grade failure injection tool for chaos engineering.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(version.GetFull())
	},
}

var injectCmd = &cobra.Command{
	Use:   "inject",
	Short: "Inject failures into targets",
	Long:  `Inject various types of failures into running processes, networks, or resources.`,
}

var injectProcessCmd = &cobra.Command{
	Use:   "process",
	Short: "Inject process-level failures",
	Long:  `Kill, pause, or crash target processes.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("inject process - not implemented")
	},
}

var injectNetworkCmd = &cobra.Command{
	Use:   "network",
	Short: "Inject network failures",
	Long:  `Add latency, packet loss, or network partitions.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("inject network - not implemented")
	},
}

var injectDiskCmd = &cobra.Command{
	Use:   "disk",
	Short: "Inject disk I/O failures",
	Long:  `Slow disk operations, fill disk space, or corrupt reads/writes.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("inject disk - not implemented")
	},
}

var injectResourceCmd = &cobra.Command{
	Use:   "resource",
	Short: "Inject resource exhaustion",
	Long:  `Exhaust CPU, memory, or file descriptors.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("inject resource - not implemented")
	},
}

type startOptions struct {
	file         string
	target       string
	listen       string
	scenarioName string
	dryRun       bool
}

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start a failure scenario from file",
	Long:  `Start executing a failure scenario defined in a YAML or JSON file.`,
	Run:   runStartCommand,
}

func runStartCommand(cmd *cobra.Command, args []string) {
	opts := parseStartFlags(cmd)

	logger.Info().
		Str("config_file", opts.file).
		Str("target", opts.target).
		Str("listen", opts.listen).
		Bool("dry_run", opts.dryRun).
		Msg("starting malice")

	cfg, warnings := loadAndValidateConfig(opts.file)

	if opts.dryRun {
		runDryRun(cfg, opts, warnings)
		return
	}

	p := setupProxyServer(cfg, opts)
	runProxyWithShutdown(p, opts)
}

func parseStartFlags(cmd *cobra.Command) startOptions {
	file, _ := cmd.Flags().GetString("file")
	target, _ := cmd.Flags().GetString("target")
	listen, _ := cmd.Flags().GetString("listen")
	scenarioName, _ := cmd.Flags().GetString("name")
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	if scenarioName == "" {
		scenarioName = "default"
	}

	return startOptions{
		file:         file,
		target:       target,
		listen:       listen,
		scenarioName: scenarioName,
		dryRun:       dryRun,
	}
}

func loadAndValidateConfig(file string) (*config.Config, []string) {
	cfg, err := config.Load(file)
	if err != nil {
		logger.Error().
			Err(err).
			Str("config_file", file).
			Msg("failed to load configuration")
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	warnings, err := config.ValidateWithWarnings(cfg)
	if err != nil {
		logger.Error().
			Err(err).
			Str("config_file", file).
			Msg("validation failed")
		fmt.Fprintf(os.Stderr, "Validation failed: %v\n", err)
		os.Exit(1)
	}

	return cfg, warnings
}

func runDryRun(cfg *config.Config, opts startOptions, warnings []string) {
	fmt.Println("DRY RUN MODE - would execute:")
	fmt.Printf("  Config file:  %s\n", opts.file)
	fmt.Printf("  Scenario:     %s\n", opts.scenarioName)
	fmt.Printf("  Listen on:    %s\n", opts.listen)
	fmt.Printf("  Proxy to:     %s\n", opts.target)
	fmt.Printf("  Rules loaded: %d\n", len(cfg.Rules))

	enabledCount := 0
	for _, rule := range cfg.Rules {
		if rule.Enabled {
			enabledCount++
		}
	}
	fmt.Printf("  Rules enabled: %d\n", enabledCount)
	fmt.Println()
	fmt.Print(config.Summary(cfg))

	if len(warnings) > 0 {
		fmt.Println()
		fmt.Println("Warnings:")
		for _, warning := range warnings {
			fmt.Printf("  - %s\n", warning)
		}
	}
}

func setupProxyServer(cfg *config.Config, opts startOptions) *proxy.Proxy {
	collector := metrics.New()

	scenarioInfo := metrics.ScenarioInfo{
		Name:       opts.scenarioName,
		ConfigFile: opts.file,
		Version:    cfg.Version,
		StartedAt:  time.Now(),
	}
	collector.SetScenarioInfo(scenarioInfo)

	proxyCfg := &proxy.Config{
		ListenAddr: opts.listen,
		TargetURL:  opts.target,
		Rules:      cfg,
	}

	p, err := proxy.New(proxyCfg, collector)
	if err != nil {
		logger.Error().
			Err(err).
			Msg("failed to create proxy")
		fmt.Fprintf(os.Stderr, "Error creating proxy: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := p.Start(ctx); err != nil {
		logger.Error().
			Err(err).
			Msg("failed to start proxy")
		fmt.Fprintf(os.Stderr, "Error starting proxy: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Malice proxy started\n")
	fmt.Printf("  Listening on: %s\n", opts.listen)
	fmt.Printf("  Proxying to:  %s\n", opts.target)
	fmt.Printf("  Scenario:     %s\n", scenarioInfo.Name)
	fmt.Printf("  Rules loaded: %d\n", len(cfg.Rules))
	fmt.Printf("\nPress Ctrl+C to stop\n")

	return p
}

func runProxyWithShutdown(p *proxy.Proxy, opts startOptions) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan

	fmt.Println("\nShutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := p.Stop(shutdownCtx); err != nil {
		logger.Error().
			Err(err).
			Msg("error during shutdown")
		fmt.Fprintf(os.Stderr, "Error during shutdown: %v\n", err)
		os.Exit(1)
	}

	logger.Info().Msg("malice stopped")
}

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop running failure injections",
	Long:  `Stop one or all active failure injections.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("stop - not implemented")
	},
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show active failure injections",
	Long:  `Display status of all running failure injections.`,
	Run: func(cmd *cobra.Command, args []string) {
		output, _ := cmd.Flags().GetString("output")

		logger.Debug().
			Str("output_format", output).
			Msg("getting status")

		collector := metrics.New()
		snapshot := collector.GetSnapshot()

		var format metrics.OutputFormat
		switch output {
		case "json":
			format = metrics.FormatJSON
		case "yaml":
			format = metrics.FormatYAML
		case "table":
			format = metrics.FormatTable
		default:
			logger.Warn().
				Str("output_format", output).
				Msg("unknown output format, defaulting to table")
			format = metrics.FormatTable
		}

		result, err := snapshot.Format(format)
		if err != nil {
			logger.Error().
				Err(err).
				Str("output_format", output).
				Msg("failed to format output")
			fmt.Fprintf(os.Stderr, "Error formatting output: %v\n", err)
			os.Exit(1)
		}

		fmt.Print(result)
	},
}

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate a scenario file",
	Long:  `Validate the syntax and structure of a failure scenario file.`,
	Run: func(cmd *cobra.Command, args []string) {
		file, _ := cmd.Flags().GetString("file")
		strict, _ := cmd.Flags().GetBool("strict")

		logger.Info().
			Str("config_file", file).
			Bool("strict", strict).
			Msg("validating configuration")

		cfg, err := config.Load(file)
		if err != nil {
			logger.Error().
				Err(err).
				Str("config_file", file).
				Msg("failed to load configuration")
			fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
			os.Exit(1)
		}

		warnings, err := config.ValidateWithWarnings(cfg)
		if err != nil {
			logger.Error().
				Err(err).
				Str("config_file", file).
				Msg("validation failed")
			fmt.Fprintf(os.Stderr, "Validation failed: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Configuration is valid!")
		fmt.Println()
		fmt.Print(config.Summary(cfg))

		if len(warnings) > 0 {
			fmt.Println()
			fmt.Println("Warnings:")
			for _, warning := range warnings {
				fmt.Printf("  - %s\n", warning)
			}

			if strict {
				logger.Warn().
					Int("warning_count", len(warnings)).
					Msg("strict mode: treating warnings as errors")
				fmt.Println()
				fmt.Println("Strict mode enabled: warnings are treated as errors")
				os.Exit(1)
			}
		}

		logger.Info().
			Str("config_file", file).
			Int("rules", len(cfg.Rules)).
			Int("warnings", len(warnings)).
			Msg("validation completed successfully")
	},
}

func init() {
	injectProcessCmd.Flags().StringP("target", "t", "", "Target process (PID or name pattern)")
	injectProcessCmd.Flags().StringP("action", "a", "kill", "Action to perform (kill, pause, crash)")
	injectProcessCmd.Flags().DurationP("duration", "d", 0, "Duration for pause action")
	injectProcessCmd.Flags().IntP("signal", "s", 9, "Signal to send (default: SIGKILL)")
	injectProcessCmd.Flags().Bool("dry-run", false, "Show what would be done without executing")

	injectNetworkCmd.Flags().StringP("target", "t", "", "Target interface or container")
	injectNetworkCmd.Flags().StringP("action", "a", "latency", "Action (latency, loss, partition)")
	injectNetworkCmd.Flags().DurationP("duration", "d", 0, "How long to inject failure")
	injectNetworkCmd.Flags().StringP("latency", "l", "100ms", "Network latency to add")
	injectNetworkCmd.Flags().StringP("loss", "p", "0%", "Packet loss percentage")
	injectNetworkCmd.Flags().String("source", "", "Source IP or CIDR")
	injectNetworkCmd.Flags().String("dest", "", "Destination IP or CIDR")
	injectNetworkCmd.Flags().Bool("dry-run", false, "Show what would be done without executing")

	injectDiskCmd.Flags().StringP("target", "t", "", "Target path or device")
	injectDiskCmd.Flags().StringP("action", "a", "slow", "Action (slow, fill, corrupt)")
	injectDiskCmd.Flags().DurationP("duration", "d", 0, "How long to inject failure")
	injectDiskCmd.Flags().StringP("delay", "l", "100ms", "I/O delay to add")
	injectDiskCmd.Flags().String("size", "1G", "Size to fill for fill action")
	injectDiskCmd.Flags().Bool("dry-run", false, "Show what would be done without executing")

	injectResourceCmd.Flags().StringP("target", "t", "", "Target process or container")
	injectResourceCmd.Flags().StringP("action", "a", "cpu", "Resource to exhaust (cpu, memory, fd)")
	injectResourceCmd.Flags().DurationP("duration", "d", 0, "How long to inject failure")
	injectResourceCmd.Flags().IntP("cpu-cores", "c", 1, "Number of CPU cores to max out")
	injectResourceCmd.Flags().String("memory", "1G", "Amount of memory to allocate")
	injectResourceCmd.Flags().Bool("dry-run", false, "Show what would be done without executing")

	injectCmd.AddCommand(injectProcessCmd)
	injectCmd.AddCommand(injectNetworkCmd)
	injectCmd.AddCommand(injectDiskCmd)
	injectCmd.AddCommand(injectResourceCmd)

	startCmd.Flags().StringP("file", "f", "", "Scenario file to execute (required)")
	startCmd.Flags().String("name", "", "Name for this scenario execution")
	startCmd.Flags().StringP("target", "t", "", "Target URL to proxy to (required)")
	startCmd.Flags().StringP("listen", "l", ":8080", "Address to listen on")
	startCmd.Flags().Bool("background", false, "Run scenario in background")
	startCmd.Flags().Bool("dry-run", false, "Show what would be executed without starting")
	startCmd.MarkFlagRequired("file")
	startCmd.MarkFlagRequired("target")

	stopCmd.Flags().String("id", "", "ID of injection to stop")
	stopCmd.Flags().String("name", "", "Name of injection to stop")
	stopCmd.Flags().Bool("all", false, "Stop all running injections")

	statusCmd.Flags().StringP("output", "o", "table", "Output format (table, json, yaml)")
	statusCmd.Flags().Bool("watch", false, "Watch for changes")

	validateCmd.Flags().StringP("file", "f", "", "Scenario file to validate (required)")
	validateCmd.Flags().Bool("strict", false, "Enable strict validation mode")
	validateCmd.MarkFlagRequired("file")

	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(injectCmd)
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(validateCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
