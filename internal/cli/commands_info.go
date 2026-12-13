package cli

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/MPCodeWriter21/digo-tui/internal/cli/schema"
	"github.com/MPCodeWriter21/digo-tui/internal/config"
	"github.com/MPCodeWriter21/digo-tui/internal/info"
	"github.com/MPCodeWriter21/digo-tui/internal/platform"
	"github.com/MPCodeWriter21/digo-tui/internal/system"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

func (a *App) newMetadataCommands() []*cobra.Command {
	return []*cobra.Command{
		a.newInfoCommand(),
		a.newSystemCommand(),
		a.newThemesCommand(),
	}
}

// ---------------------------------------------------------------------------
// info

type infoFieldData struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type infoContentData struct {
	MIME    string          `json:"mime,omitempty"`
	Kind    string          `json:"kind,omitempty"`
	Fields  []infoFieldData `json:"fields"`
	Message string          `json:"message,omitempty"`
}

type infoEntryData struct {
	Path          string          `json:"path"`
	Name          string          `json:"name"`
	Extension     string          `json:"extension,omitempty"`
	Size          int64           `json:"size"`
	Mode          string          `json:"mode"`
	ModifiedAt    string          `json:"modified_at,omitempty"`
	AccessedAt    string          `json:"accessed_at,omitempty"`
	CreatedAt     string          `json:"created_at,omitempty"`
	ReadOnly      bool            `json:"read_only"`
	Owner         string          `json:"owner,omitempty"`
	Group         string          `json:"group,omitempty"`
	Identity      string          `json:"identity,omitempty"`
	Links         uint64          `json:"links,omitempty"`
	Symlink       bool            `json:"symlink,omitempty"`
	SymlinkTarget string          `json:"symlink_target,omitempty"`
	SymlinkBroken bool            `json:"symlink_broken,omitempty"`
	Content       infoContentData `json:"content"`
	SHA256        string          `json:"sha256,omitempty"`
}

type infoData struct {
	Entries []infoEntryData `json:"entries"`
}

func (a *App) newInfoCommand() *cobra.Command {
	var hash bool
	command := &cobra.Command{
		Use:   "info PATH...",
		Short: "Show metadata, a content probe, and an optional hash",
		Args:  cobra.MinimumNArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			paths := append([]string(nil), args...)
			if len(paths) == 0 {
				inputs, err := a.readInputPaths()
				if err != nil {
					return err
				}
				paths = inputs
			} else if a.flags.From != "" || a.flags.Null {
				return usagef("info takes path arguments or --from, not both")
			}
			if len(paths) == 0 {
				return usagef("info needs at least one path")
			}

			data := infoData{Entries: make([]infoEntryData, 0, len(paths))}
			issues := make([]schema.Issue, 0)
			for _, raw := range paths {
				resolved, err := platform.ExpandPath(raw)
				if err != nil {
					issues = append(issues, schema.Issue{Op: "resolve", Path: raw, Message: err.Error()})
					continue
				}
				metadata, err := info.Collect(resolved)
				if err != nil {
					issues = append(issues, schema.Issue{Op: "stat", Path: resolved, Message: err.Error()})
					continue
				}
				entry := infoEntry(metadata)
				entry.Content = probeContent(resolved)
				if hash && metadata.Mode.IsRegular() {
					digest, err := info.SHA256(resolved)
					if err != nil {
						issues = append(issues, schema.Issue{Op: "hash", Path: resolved, Message: err.Error()})
					} else {
						entry.SHA256 = digest
					}
				}
				data.Entries = append(data.Entries, entry)
			}

			if !a.flags.JSON {
				for index, entry := range data.Entries {
					if index > 0 {
						a.printer.Summary("")
					}
					a.printInfoEntry(entry)
				}
			}
			return a.finishIssues("info", "", data, issues)
		},
	}
	command.Flags().BoolVar(&hash, "sha256", false, "hash each regular file with SHA-256")
	return command
}

func infoEntry(metadata info.Metadata) infoEntryData {
	entry := infoEntryData{
		Path:          metadata.Path,
		Name:          metadata.Name,
		Extension:     metadata.Extension,
		Size:          metadata.Size,
		Mode:          metadata.Mode.String(),
		ModifiedAt:    formatTime(metadata.ModTime),
		ReadOnly:      metadata.ReadOnly,
		Owner:         metadata.Owner,
		Group:         metadata.Group,
		Identity:      metadata.Identity,
		Links:         metadata.Links,
		Symlink:       metadata.Symlink,
		SymlinkTarget: metadata.SymlinkTarget,
		SymlinkBroken: metadata.SymlinkBroken,
	}
	if metadata.AccessKnown {
		entry.AccessedAt = formatTime(metadata.AccessTime)
	}
	if metadata.CreateKnown {
		entry.CreatedAt = formatTime(metadata.CreateTime)
	}
	return entry
}

func probeContent(path string) infoContentData {
	content := info.Probe(path)
	data := infoContentData{
		MIME:    content.MIME,
		Kind:    content.Kind,
		Fields:  make([]infoFieldData, 0, len(content.Fields)),
		Message: content.Message,
	}
	for _, field := range content.Fields {
		data.Fields = append(data.Fields, infoFieldData{Label: field.Label, Value: field.Value})
	}
	return data
}

func (a *App) printInfoEntry(entry infoEntryData) {
	a.printer.Summary("%s", entry.Path)
	rows := [][2]string{
		{"Name", entry.Name},
		{"Type", entry.Content.Kind},
		{"Size", fmt.Sprintf("%s (%d bytes)", info.FormatSize(entry.Size), entry.Size)},
		{"Mode", entry.Mode},
		{"Modified", entry.ModifiedAt},
	}
	if entry.CreatedAt != "" {
		rows = append(rows, [2]string{"Created", entry.CreatedAt})
	}
	if entry.AccessedAt != "" {
		rows = append(rows, [2]string{"Accessed", entry.AccessedAt})
	}
	if entry.Owner != "" || entry.Group != "" {
		rows = append(rows, [2]string{"Owner", strings.TrimSpace(entry.Owner + " " + entry.Group)})
	}
	if entry.Symlink {
		target := entry.SymlinkTarget
		if entry.SymlinkBroken {
			target += " (broken)"
		}
		rows = append(rows, [2]string{"Symlink", target})
	}
	if entry.Content.MIME != "" {
		rows = append(rows, [2]string{"MIME", entry.Content.MIME})
	}
	if entry.SHA256 != "" {
		rows = append(rows, [2]string{"SHA-256", entry.SHA256})
	}
	for _, row := range rows {
		if row[1] == "" {
			continue
		}
		a.printer.Summary("  %-10s %s", row[0], row[1])
	}
	for _, field := range entry.Content.Fields {
		a.printer.Summary("  %-10s %s", field.Label, field.Value)
	}
	if entry.Content.Message != "" {
		a.printer.Notice("%s", entry.Content.Message)
	}
}

// ---------------------------------------------------------------------------
// system

type hostData struct {
	Hostname    string `json:"hostname"`
	OS          string `json:"os,omitempty"`
	Kernel      string `json:"kernel,omitempty"`
	Arch        string `json:"arch,omitempty"`
	Uptime      string `json:"uptime,omitempty"`
	UptimeKnown bool   `json:"uptime_known"`
	Note        string `json:"note,omitempty"`
}

type cpuData struct {
	Model         string `json:"model,omitempty"`
	Sockets       int    `json:"sockets,omitempty"`
	PhysicalCores int    `json:"physical_cores,omitempty"`
	LogicalCores  int    `json:"logical_cores,omitempty"`
	FrequencyMHz  int    `json:"frequency_mhz,omitempty"`
	Note          string `json:"note,omitempty"`
}

type memoryData struct {
	Total     uint64 `json:"total"`
	Used      uint64 `json:"used"`
	Available uint64 `json:"available"`
	SwapTotal uint64 `json:"swap_total,omitempty"`
	SwapUsed  uint64 `json:"swap_used,omitempty"`
	Note      string `json:"note,omitempty"`
}

type gpuData struct {
	Name   string `json:"name"`
	Vendor string `json:"vendor,omitempty"`
	Memory uint64 `json:"memory,omitempty"`
	Driver string `json:"driver,omitempty"`
	Note   string `json:"note,omitempty"`
}

type diskData struct {
	Mount      string `json:"mount"`
	Device     string `json:"device,omitempty"`
	Filesystem string `json:"filesystem,omitempty"`
	Total      uint64 `json:"total"`
	Free       uint64 `json:"free"`
	ReadOnly   bool   `json:"read_only,omitempty"`
	Removable  bool   `json:"removable,omitempty"`
	Model      string `json:"model,omitempty"`
	Serial     string `json:"serial,omitempty"`
	Note       string `json:"note,omitempty"`
}

type networkData struct {
	Name      string   `json:"name"`
	MAC       string   `json:"mac,omitempty"`
	Addresses []string `json:"addresses"`
	Up        bool     `json:"up"`
	MTU       int      `json:"mtu,omitempty"`
	Loopback  bool     `json:"loopback,omitempty"`
	Hardware  bool     `json:"hardware,omitempty"`
	Note      string   `json:"note,omitempty"`
}

type temperatureData struct {
	Source  string  `json:"source"`
	Celsius float64 `json:"celsius"`
}

type smartData struct {
	Device string `json:"device"`
	Health string `json:"health,omitempty"`
	Note   string `json:"note,omitempty"`
}

type healthData struct {
	Temperatures    []temperatureData `json:"temperatures"`
	SMART           []smartData       `json:"smart"`
	TemperatureNote string            `json:"temperature_note,omitempty"`
	SMARTNote       string            `json:"smart_note,omitempty"`
}

type systemData struct {
	Sections []string      `json:"sections"`
	Host     *hostData     `json:"host,omitempty"`
	CPU      *cpuData      `json:"cpu,omitempty"`
	Memory   *memoryData   `json:"memory,omitempty"`
	GPUs     []gpuData     `json:"gpus,omitempty"`
	Disks    []diskData    `json:"disks,omitempty"`
	Networks []networkData `json:"networks,omitempty"`
	Health   *healthData   `json:"health,omitempty"`
}

var systemSections = []string{"host", "cpu", "memory", "gpu", "disk", "network", "health"}

func (a *App) newSystemCommand() *cobra.Command {
	var sections []string
	command := &cobra.Command{
		Use:   "system",
		Short: "Show host, CPU, memory, GPU, disk, network, and health details",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			selected, err := parseSections(sections)
			if err != nil {
				return err
			}
			inventory := system.Collect(cmd.Context())
			data := systemPayload(inventory, selected)

			if !a.flags.JSON {
				a.printSystem(data)
			}
			return a.emitJSON("system", "", data)
		},
	}
	command.Flags().StringSliceVar(&sections, "section", nil, "show only host, cpu, memory, gpu, disk, network, or health")
	return command
}

func parseSections(values []string) (map[string]bool, error) {
	if len(values) == 0 {
		values = []string{"all"}
	}
	selected := make(map[string]bool, len(systemSections))
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			name := strings.ToLower(strings.TrimSpace(part))
			switch name {
			case "":
				continue
			case "all":
				for _, section := range systemSections {
					selected[section] = true
				}
			case "gpus":
				selected["gpu"] = true
			case "disks":
				selected["disk"] = true
			case "networks":
				selected["network"] = true
			default:
				known := false
				for _, section := range systemSections {
					if name == section {
						known = true
						break
					}
				}
				if !known {
					return nil, usagef("unknown --section %q; use host, cpu, memory, gpu, disk, network, health, or all", part)
				}
				selected[name] = true
			}
		}
	}
	if len(selected) == 0 {
		return nil, usagef("--section needs at least one section")
	}
	return selected, nil
}

func systemPayload(inventory system.Inventory, selected map[string]bool) systemData {
	data := systemData{Sections: make([]string, 0, len(selected))}
	for _, section := range systemSections {
		if selected[section] {
			data.Sections = append(data.Sections, section)
		}
	}
	if selected["host"] {
		data.Host = &hostData{
			Hostname:    inventory.Host.Hostname,
			OS:          inventory.Host.OS,
			Kernel:      inventory.Host.Kernel,
			Arch:        inventory.Host.Arch,
			Uptime:      durationString(inventory.Host.Uptime),
			UptimeKnown: inventory.Host.UptimeKnown,
			Note:        inventory.Host.Note,
		}
	}
	if selected["cpu"] {
		data.CPU = &cpuData{
			Model:         inventory.CPU.Model,
			Sockets:       inventory.CPU.Sockets,
			PhysicalCores: inventory.CPU.PhysicalCores,
			LogicalCores:  inventory.CPU.LogicalCores,
			FrequencyMHz:  inventory.CPU.FrequencyMHz,
			Note:          inventory.CPU.Note,
		}
	}
	if selected["memory"] {
		data.Memory = &memoryData{
			Total:     inventory.Memory.Total,
			Used:      inventory.Memory.Used,
			Available: inventory.Memory.Available,
			SwapTotal: inventory.Memory.SwapTotal,
			SwapUsed:  inventory.Memory.SwapUsed,
			Note:      inventory.Memory.Note,
		}
	}
	if selected["gpu"] {
		data.GPUs = make([]gpuData, 0, len(inventory.GPUs))
		for _, gpu := range inventory.GPUs {
			data.GPUs = append(data.GPUs, gpuData{
				Name: gpu.Name, Vendor: gpu.Vendor, Memory: gpu.Memory, Driver: gpu.Driver, Note: gpu.Note,
			})
		}
	}
	if selected["disk"] {
		data.Disks = make([]diskData, 0, len(inventory.Disks))
		for _, disk := range inventory.Disks {
			data.Disks = append(data.Disks, diskData{
				Mount: disk.Mount, Device: disk.Device, Filesystem: disk.Filesystem,
				Total: disk.Total, Free: disk.Free, ReadOnly: disk.ReadOnly,
				Removable: disk.Removable, Model: disk.Model, Serial: disk.Serial, Note: disk.Note,
			})
		}
	}
	if selected["network"] {
		data.Networks = make([]networkData, 0, len(inventory.Networks))
		for _, network := range inventory.Networks {
			data.Networks = append(data.Networks, networkData{
				Name: network.Name, MAC: network.MAC, Addresses: append([]string(nil), network.Addresses...),
				Up: network.Up, MTU: network.MTU, Loopback: network.Loopback,
				Hardware: network.Hardware, Note: network.Note,
			})
		}
	}
	if selected["health"] {
		health := &healthData{
			Temperatures:    make([]temperatureData, 0, len(inventory.Health.Temperatures)),
			SMART:           make([]smartData, 0, len(inventory.Health.SMART)),
			TemperatureNote: inventory.Health.TemperatureNote,
			SMARTNote:       inventory.Health.SMARTNote,
		}
		for _, temperature := range inventory.Health.Temperatures {
			health.Temperatures = append(health.Temperatures, temperatureData{
				Source: temperature.Source, Celsius: temperature.Celsius,
			})
		}
		for _, smart := range inventory.Health.SMART {
			health.SMART = append(health.SMART, smartData{
				Device: smart.Device, Health: smart.Health, Note: smart.Note,
			})
		}
		data.Health = health
	}
	return data
}

func (a *App) printSystem(data systemData) {
	if data.Host != nil {
		a.printer.Summary("Host")
		rows := [][]string{
			{"Hostname", data.Host.Hostname},
			{"OS", data.Host.OS},
			{"Kernel", data.Host.Kernel},
			{"Arch", data.Host.Arch},
			{"Uptime", data.Host.Uptime},
		}
		if data.Host.Note != "" {
			rows = append(rows, []string{"Note", data.Host.Note})
		}
		_ = a.printer.Table([]string{"Field", "Value"}, rows)
	}
	if data.CPU != nil {
		a.printer.Summary("CPU")
		rows := [][]string{
			{"Model", data.CPU.Model},
			{"Sockets", formatCount(int64(data.CPU.Sockets))},
			{"Physical cores", formatCount(int64(data.CPU.PhysicalCores))},
			{"Logical cores", formatCount(int64(data.CPU.LogicalCores))},
			{"Frequency", fmt.Sprintf("%d MHz", data.CPU.FrequencyMHz)},
		}
		if data.CPU.Note != "" {
			rows = append(rows, []string{"Note", data.CPU.Note})
		}
		_ = a.printer.Table([]string{"Field", "Value"}, rows)
	}
	if data.Memory != nil {
		a.printer.Summary("Memory")
		rows := [][]string{
			{"Total", info.FormatSize(int64(data.Memory.Total))},
			{"Used", info.FormatSize(int64(data.Memory.Used))},
			{"Available", info.FormatSize(int64(data.Memory.Available))},
			{"Swap", info.FormatSize(int64(data.Memory.SwapUsed)) + " / " + info.FormatSize(int64(data.Memory.SwapTotal))},
		}
		if data.Memory.Note != "" {
			rows = append(rows, []string{"Note", data.Memory.Note})
		}
		_ = a.printer.Table([]string{"Field", "Value"}, rows)
	}
	if len(data.GPUs) > 0 {
		a.printer.Summary("GPUs")
		rows := make([][]string, 0, len(data.GPUs))
		for _, gpu := range data.GPUs {
			rows = append(rows, []string{gpu.Name, gpu.Vendor, info.FormatSize(int64(gpu.Memory)), gpu.Driver})
		}
		_ = a.printer.Table([]string{"Name", "Vendor", "Memory", "Driver"}, rows)
	}
	if len(data.Disks) > 0 {
		a.printer.Summary("Disks")
		rows := make([][]string, 0, len(data.Disks))
		for _, disk := range data.Disks {
			rows = append(rows, []string{disk.Mount, disk.Filesystem, info.FormatSize(int64(disk.Total)), info.FormatSize(int64(disk.Free)), disk.Device})
		}
		_ = a.printer.Table([]string{"Mount", "FS", "Total", "Free", "Device"}, rows)
	}
	if len(data.Networks) > 0 {
		a.printer.Summary("Networks")
		rows := make([][]string, 0, len(data.Networks))
		for _, network := range data.Networks {
			state := "down"
			if network.Up {
				state = "up"
			}
			rows = append(rows, []string{network.Name, state, network.MAC, strings.Join(network.Addresses, ", ")})
		}
		_ = a.printer.Table([]string{"Name", "State", "MAC", "Addresses"}, rows)
	}
	if data.Health != nil {
		a.printer.Summary("Health")
		rows := make([][]string, 0)
		for _, temperature := range data.Health.Temperatures {
			rows = append(rows, []string{"temperature", temperature.Source, fmt.Sprintf("%.1f C", temperature.Celsius)})
		}
		for _, smart := range data.Health.SMART {
			rows = append(rows, []string{"smart", smart.Device, smart.Health})
		}
		_ = a.printer.Table([]string{"Kind", "Source", "State"}, rows)
	}
}

func durationString(value time.Duration) string {
	if value <= 0 {
		return ""
	}
	total := int64(value / time.Second)
	days := total / 86400
	hours := (total % 86400) / 3600
	minutes := (total % 3600) / 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

// ---------------------------------------------------------------------------
// themes

type themeEntryData struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Source      string `json:"source"`
}

type themesData struct {
	Themes []themeEntryData `json:"themes"`
	Total  int              `json:"total"`
}

type themeColorsData struct {
	Background string `json:"background"`
	Foreground string `json:"foreground"`
	Accent     string `json:"accent"`
	Muted      string `json:"muted"`
	Border     string `json:"border"`
	Selection  string `json:"selection"`
	Selected   string `json:"selected"`
	Error      string `json:"error"`
	Success    string `json:"success"`
	Warning    string `json:"warning"`
}

type themeShowData struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Source      string          `json:"source"`
	Colors      themeColorsData `json:"colors"`
}

func (a *App) newThemesCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "themes",
		Short: "List or show registered color palettes",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	command.AddCommand(a.newThemesListCommand(), a.newThemesShowCommand())
	return command
}

func (a *App) newThemesListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List registered themes",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			custom, issues, err := a.loadThemes(cmd)
			if err != nil {
				return err
			}
			data := themesData{Themes: make([]themeEntryData, 0)}
			for _, palette := range theme.List() {
				source := "builtin"
				if custom[strings.ToLower(palette.Name)] {
					source = "custom"
				}
				data.Themes = append(data.Themes, themeEntryData{
					Name: palette.Name, Description: palette.Description, Source: source,
				})
			}
			data.Total = len(data.Themes)
			if !a.flags.JSON {
				rows := make([][]string, 0, len(data.Themes))
				for _, entry := range data.Themes {
					rows = append(rows, []string{entry.Name, entry.Source, entry.Description})
				}
				_ = a.printer.Table([]string{"Name", "Source", "Description"}, rows)
			}
			return a.finishIssues("themes list", "", data, issues)
		},
	}
}

func (a *App) newThemesShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show NAME",
		Short: "Show one theme's colors",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			custom, issues, err := a.loadThemes(cmd)
			if err != nil {
				return err
			}
			palette, ok := theme.Get(args[0])
			if !ok {
				return runtimef("unknown theme %q", args[0])
			}
			source := "builtin"
			if custom[strings.ToLower(palette.Name)] {
				source = "custom"
			}
			data := themeShowData{
				Name:        palette.Name,
				Description: palette.Description,
				Source:      source,
				Colors: themeColorsData{
					Background: string(palette.Background),
					Foreground: string(palette.Foreground),
					Accent:     string(palette.Accent),
					Muted:      string(palette.Muted),
					Border:     string(palette.Border),
					Selection:  string(palette.Selection),
					Selected:   string(palette.Selected),
					Error:      string(palette.Error),
					Success:    string(palette.Success),
					Warning:    string(palette.Warning),
				},
			}
			if !a.flags.JSON {
				a.printer.Summary("%s (%s)", data.Name, data.Description)
				_ = a.printer.Table([]string{"Color", "Value"}, [][]string{
					{"Background", data.Colors.Background},
					{"Foreground", data.Colors.Foreground},
					{"Accent", data.Colors.Accent},
					{"Muted", data.Colors.Muted},
					{"Border", data.Colors.Border},
					{"Selection", data.Colors.Selection},
					{"Selected", data.Colors.Selected},
					{"Error", data.Colors.Error},
					{"Success", data.Colors.Success},
					{"Warning", data.Colors.Warning},
				})
			}
			return a.finishIssues("themes show", "", data, issues)
		},
	}
}

// loadThemes registers the user palettes the same way the TUI does and returns
// the set of custom names plus non-fatal load problems.
func (a *App) loadThemes(cmd *cobra.Command) (map[string]bool, []schema.Issue, error) {
	rt, err := a.ResolveDirectory(cmd, ".")
	if err != nil {
		return nil, nil, err
	}
	dir := strings.TrimSpace(rt.Config.UI.ThemeDir)
	if dir == "" {
		if userDir, err := platform.UserConfigDir(config.AppDirName); err == nil {
			dir = filepath.Join(userDir, "themes")
		}
	} else if expanded, err := platform.ExpandPath(dir); err == nil {
		dir = expanded
	}
	palettes, problems := theme.LoadDir(dir)
	theme.Register(palettes...)
	custom := make(map[string]bool, len(palettes))
	for _, palette := range palettes {
		custom[strings.ToLower(palette.Name)] = true
	}
	issues := make([]schema.Issue, 0, len(problems))
	for _, problem := range problems {
		issues = append(issues, schema.Issue{Op: "themes", Message: problem.Error()})
	}
	return custom, issues, nil
}
