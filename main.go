package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/rkmsh/marker/internal/capture"
	"github.com/rkmsh/marker/internal/config"
	"github.com/rkmsh/marker/internal/markdown"
	"github.com/rkmsh/marker/internal/shell"
)

const version = "0.1.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "marker: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	// Check for subcommands before flag parsing when not starting with '-'.
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "init":
			if len(args) < 2 {
				return fmt.Errorf("usage: marker init <bash|zsh>")
			}
			script, err := shell.InitScript(args[1])
			if err != nil {
				return err
			}
			fmt.Print(script)
			return nil
		case "status":
			return printStatus("")
		case "run":
			if len(args) < 2 {
				return fmt.Errorf("usage: marker run <command> [args...]")
			}
			return runDirectCommand("", "", false, "", args[1:])
		}
	}

	fs := flag.NewFlagSet("marker", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var (
		outputFlag  string
		cmdFlag     string
		configFlag  string
		langFlag    string
		noTeeFlag   bool
		statusFlag  bool
		versionFlag bool
	)

	fs.StringVar(&outputFlag, "o", "", "set/update the output markdown file path")
	fs.StringVar(&cmdFlag, "c", "", "explicit command string to record when piping")
	fs.StringVar(&configFlag, "config", "", "path to config file (default ~/.config/marker/config.json)")
	fs.StringVar(&langFlag, "lang", "", "code block language (default from config, 'sh')")
	fs.BoolVar(&noTeeFlag, "q", false, "do not echo piped output to stdout")
	fs.BoolVar(&noTeeFlag, "no-tee", false, "do not echo piped output to stdout")
	fs.BoolVar(&statusFlag, "s", false, "show current configuration")
	fs.BoolVar(&statusFlag, "status", false, "show current configuration")
	fs.BoolVar(&versionFlag, "v", false, "print version")
	fs.BoolVar(&versionFlag, "version", false, "print version")

	fs.Usage = printUsage

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}

	if versionFlag {
		fmt.Printf("marker v%s\n", version)
		return nil
	}

	cfgPath, cfg, err := loadConfig(configFlag)
	if err != nil {
		return err
	}

	if statusFlag {
		return printStatusWithConfig(cfgPath, cfg)
	}

	// Update configured output file if -o was provided.
	if outputFlag != "" {
		expanded, err := config.ExpandPath(outputFlag)
		if err != nil {
			return fmt.Errorf("expand output path: %w", err)
		}
		cfg.OutputFile = expanded
		if err := config.Save(cfgPath, cfg); err != nil {
			return fmt.Errorf("save config: %w", err)
		}
		if !isPiped() && fs.NArg() == 0 {
			fmt.Printf("Output file set to: %s\n", cfg.OutputFile)
			return nil
		}
	}

	// Direct command execution: `marker -- ls -la` or `marker <flags> -- <cmd...>`
	if fs.NArg() > 0 {
		return runDirectCommand(configFlag, langFlag, noTeeFlag, outputFlag, fs.Args())
	}

	// Piped input mode: `ls -la | marker`
	if isPiped() {
		return handlePipedInput(cfg, cmdFlag, langFlag, noTeeFlag)
	}

	printUsage()
	return nil
}

func loadConfig(configFlag string) (string, *config.Config, error) {
	cfgPath := configFlag
	if cfgPath == "" {
		var err error
		cfgPath, err = config.DefaultConfigPath()
		if err != nil {
			return "", nil, fmt.Errorf("resolve config path: %w", err)
		}
	} else {
		var err error
		cfgPath, err = config.ExpandPath(cfgPath)
		if err != nil {
			return "", nil, fmt.Errorf("expand config path: %w", err)
		}
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		return "", nil, fmt.Errorf("load config %s: %w", cfgPath, err)
	}
	return cfgPath, cfg, nil
}

func handlePipedInput(cfg *config.Config, cmdFlag, langFlag string, noTee bool) error {
	var buf bytes.Buffer
	var reader io.Reader = os.Stdin
	if cfg.Tee && !noTee {
		reader = io.TeeReader(os.Stdin, os.Stdout)
	}
	if _, err := io.Copy(&buf, reader); err != nil {
		return fmt.Errorf("read stdin: %w", err)
	}

	output := buf.String()
	if cfg.StripANSI {
		output = capture.StripANSI(output)
	}

	lang := cfg.Lang
	if langFlag != "" {
		lang = langFlag
	}

	detectedCmd := capture.DetectCommand(cmdFlag)
	if detectedCmd == "" && cmdFlag == "" {
		fmt.Fprintln(os.Stderr, `marker: hint: command name not detected; run 'eval "$(marker init zsh)"' (or bash) or pass -c "cmd"`)
	}

	return markdown.Append(cfg.OutputFile, markdown.Entry{
		Command: detectedCmd,
		Output:  output,
		Lang:    lang,
		Prompt:  cfg.Prompt,
	})
}

func runDirectCommand(configFlag, langFlag string, noTee bool, outputOverride string, cmdArgs []string) error {
	_, cfg, err := loadConfig(configFlag)
	if err != nil {
		return err
	}

	targetFile := cfg.OutputFile
	if outputOverride != "" {
		targetFile, err = config.ExpandPath(outputOverride)
		if err != nil {
			return err
		}
	}

	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
	cmd.Stdin = os.Stdin

	var buf bytes.Buffer
	if cfg.Tee && !noTee {
		mw := io.MultiWriter(os.Stdout, &buf)
		cmd.Stdout = mw
		cmd.Stderr = mw
	} else {
		cmd.Stdout = &buf
		cmd.Stderr = &buf
	}

	runErr := cmd.Run()

	output := buf.String()
	if cfg.StripANSI {
		output = capture.StripANSI(output)
	}

	lang := cfg.Lang
	if langFlag != "" {
		lang = langFlag
	}

	cmdStr := formatCmdArgs(cmdArgs)
	if appendErr := markdown.Append(targetFile, markdown.Entry{
		Command: cmdStr,
		Output:  output,
		Lang:    lang,
		Prompt:  cfg.Prompt,
	}); appendErr != nil {
		return appendErr
	}

	return runErr
}

func formatCmdArgs(args []string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		if strings.ContainsAny(a, " \t\n\"'\\") {
			quoted[i] = fmt.Sprintf("%q", a)
		} else {
			quoted[i] = a
		}
	}
	return strings.Join(quoted, " ")
}

func isPiped() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) == 0
}

func printStatus(configFlag string) error {
	cfgPath, cfg, err := loadConfig(configFlag)
	if err != nil {
		return err
	}
	return printStatusWithConfig(cfgPath, cfg)
}

func printStatusWithConfig(cfgPath string, cfg *config.Config) error {
	out := cfg.OutputFile
	if out == "" {
		out = "(not set)"
	}
	fmt.Printf("Config file : %s\n", cfgPath)
	fmt.Printf("Output file : %s\n", out)
	fmt.Printf("Language    : %s\n", cfg.Lang)
	fmt.Printf("Prompt      : %q\n", cfg.Prompt)
	fmt.Printf("Tee output  : %v\n", cfg.Tee)
	fmt.Printf("Strip ANSI  : %v\n", cfg.StripANSI)
	return nil
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `marker v%s - record terminal commands and outputs to a markdown file

Usage:
  marker -o <path>               Set the target markdown file in config
  <command> | marker             Append piped command & output to markdown file
  <command> | marker -c "<cmd>"  Explicitly specify command name when piping
  marker -- <command> [args...]  Run command directly and append to markdown file
  marker init <bash|zsh>         Print shell hook for automatic command capture
  marker status                  Show current configuration

Flags:
  -o <path>        Set/update the output markdown file path
  -c <cmd>         Explicit command string to record when piping
  --config <path>  Path to config file (default ~/.config/marker/config.json)
  --lang <lang>    Code fence language (default "sh")
  -q, --no-tee     Do not echo piped output to stdout
  -s, --status     Show current configuration
  -v, --version    Print version
  -h, --help       Show this help message
`, version)
}
