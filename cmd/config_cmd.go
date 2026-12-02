package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/config"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/output"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
)

func (a *App) newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Show or set local Admin URL / username; manage named profiles",
		RunE:  helpOnly,
	}
	cmd.AddCommand(a.newConfigShowCmd(), a.newConfigSetCmd(), a.newConfigProfileCmd())
	return cmd
}

func (a *App) newConfigShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "show",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.ok(cmd, map[string]any{
				"profile":          a.profile,
				"config_path":      a.configPath,
				"session_path":     a.sessionPath,
				"audit_path":       a.auditPath,
				"base_url":         a.settings.BaseURL,
				"username":         a.settings.Username,
				"has_password_env": a.settings.Password != "",
				"has_access_token": a.settings.AccessToken != "",
				"has_session":      a.client != nil && a.client.Session.CookieValue != "",
				"format":           a.format,
			})
		},
	}
	mark(cmd, risk.Read, "Show resolved config without secrets")
	return cmd
}

func (a *App) newConfigSetCmd() *cobra.Command {
	var baseURL, username string
	cmd := &cobra.Command{
		Use:  "set",
		Long: "Write base_url / username into the active profile config.json. Password and accessToken are never written.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			changedAny := false
			if strings.TrimSpace(baseURL) != "" {
				a.cfg.BaseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
				changedAny = true
			}
			if cmd.Flags().Changed("username") {
				a.cfg.Username = strings.TrimSpace(username)
				changedAny = true
			}
			if !changedAny {
				return a.fail(cmd, risk.Write, fmt.Errorf("pass --base-url and/or --username"))
			}
			if a.dryRun {
				return a.write(cmd, envelopeDryWrite("config set", map[string]any{
					"base_url": a.cfg.BaseURL, "username": a.cfg.Username, "path": a.configPath, "profile": a.profile,
				}))
			}
			if err := config.EnsureProfile(a.configDir, a.profile); err != nil {
				return a.fail(cmd, risk.Write, err)
			}
			if err := config.Save(a.configPath, a.cfg); err != nil {
				return a.fail(cmd, risk.Write, annotateConfigWrite(a.configPath, err))
			}
			return a.ok(cmd, map[string]any{
				"profile":     a.profile,
				"config_path": a.configPath,
				"base_url":    a.cfg.BaseURL,
				"username":    a.cfg.Username,
			})
		},
	}
	cmd.Flags().StringVar(&baseURL, "base-url", "", "Admin base URL including /xxl-job-admin")
	cmd.Flags().StringVar(&username, "username", "", "default username for auth login")
	mark(cmd, risk.Write, "Save base_url/username to local config.json")
	return cmd
}

func (a *App) newConfigProfileCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile",
		Short: "Manage named config profiles",
		Long: `Named profiles isolate base_url and session cookie per environment.

The default profile keeps the legacy flat layout (config.json + session.json).
Other profiles live under profiles/<name>/ in the xxljob config directory.
Passwords and tokens are never stored in config.json.`,
		RunE: helpOnly,
	}
	cmd.AddCommand(
		a.newConfigProfileList(),
		a.newConfigProfileShow(),
		a.newConfigProfileUse(),
		a.newConfigProfileSet(),
	)
	return cmd
}

func (a *App) newConfigProfileList() *cobra.Command {
	cmd := &cobra.Command{
		Use: "list",
		RunE: func(cmd *cobra.Command, _ []string) error {
			configDir, err := config.Dir()
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			current, err := config.CurrentProfile(configDir)
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			names, err := config.ListProfiles(configDir)
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			items := make([]map[string]any, 0, len(names))
			for _, name := range names {
				cfgPath, sessPath, err := config.PathsForProfile(configDir, name)
				if err != nil {
					return a.fail(cmd, risk.Read, err)
				}
				items = append(items, map[string]any{
					"name":         name,
					"current":      name == current,
					"config_path":  cfgPath,
					"session_path": sessPath,
				})
			}
			return a.ok(cmd, map[string]any{
				"current":  current,
				"profiles": items,
			})
		},
	}
	mark(cmd, risk.Read, "List named profiles")
	return cmd
}

func (a *App) newConfigProfileShow() *cobra.Command {
	cmd := &cobra.Command{
		Use:  "show [name]",
		Args: cobra.MaximumNArgs(1),
		Long: "Show one profile's stored config (no secrets). Defaults to the active profile.",
		RunE: func(cmd *cobra.Command, args []string) error {
			configDir, err := config.Dir()
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			name := a.profile
			if len(args) == 1 {
				name = args[0]
			}
			if err := config.ValidateProfileName(name); err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			cfgPath, sessPath, err := config.PathsForProfile(configDir, name)
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			file, err := config.Load(cfgPath)
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			_, hasSess, _ := config.LoadSession(sessPath)
			current, _ := config.CurrentProfile(configDir)
			return a.ok(cmd, map[string]any{
				"name":         name,
				"current":      name == current,
				"config_path":  cfgPath,
				"session_path": sessPath,
				"base_url":     file.BaseURL,
				"username":     file.Username,
				"has_session":  hasSess,
			})
		},
	}
	mark(cmd, risk.Read, "Show one profile without secrets")
	return cmd
}

func (a *App) newConfigProfileUse() *cobra.Command {
	cmd := &cobra.Command{
		Use:  "use <name>",
		Args: cobra.ExactArgs(1),
		Long: "Set the current profile in profiles.json (creates the profile directory if needed).",
		Example: `  xxljob config profile use lab
  xxljob config profile use default`,
		RunE: func(cmd *cobra.Command, args []string) error {
			configDir, err := config.Dir()
			if err != nil {
				return a.fail(cmd, risk.Write, err)
			}
			name := args[0]
			if a.dryRun {
				return a.write(cmd, output.Envelope{
					OK: true, DryRun: true, Risk: risk.Write,
					Would: map[string]any{"action": "config profile use", "profile": name},
				})
			}
			if err := config.SetCurrent(configDir, name); err != nil {
				return a.fail(cmd, risk.Write, err)
			}
			cfgPath, sessPath, err := config.PathsForProfile(configDir, name)
			if err != nil {
				return a.fail(cmd, risk.Write, err)
			}
			return a.ok(cmd, map[string]any{
				"profile":      name,
				"config_path":  cfgPath,
				"session_path": sessPath,
			})
		},
	}
	mark(cmd, risk.Write, "Switch the current named profile")
	return cmd
}

func (a *App) newConfigProfileSet() *cobra.Command {
	var baseURL, username string
	cmd := &cobra.Command{
		Use:  "set <name>",
		Args: cobra.ExactArgs(1),
		Long: "Write base_url / username into a named profile's config.json. Password/token never written.",
		Example: `  xxljob config profile set lab --base-url http://192.168.100.41:8788/xxl-job-admin
  xxljob config profile set lab --username admin`,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if err := config.ValidateProfileName(name); err != nil {
				return a.fail(cmd, risk.Write, err)
			}
			configDir, err := config.Dir()
			if err != nil {
				return a.fail(cmd, risk.Write, err)
			}
			if err := config.EnsureProfile(configDir, name); err != nil {
				return a.fail(cmd, risk.Write, err)
			}
			cfgPath, _, err := config.PathsForProfile(configDir, name)
			if err != nil {
				return a.fail(cmd, risk.Write, err)
			}
			file, err := config.Load(cfgPath)
			if err != nil {
				return a.fail(cmd, risk.Write, err)
			}
			changedAny := false
			if strings.TrimSpace(baseURL) != "" {
				file.BaseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
				changedAny = true
			}
			if cmd.Flags().Changed("username") {
				file.Username = strings.TrimSpace(username)
				changedAny = true
			}
			if !changedAny {
				return a.fail(cmd, risk.Write, fmt.Errorf("pass --base-url and/or --username"))
			}
			if a.dryRun {
				return a.write(cmd, envelopeDryWrite("config profile set", map[string]any{
					"profile": name, "base_url": file.BaseURL, "username": file.Username, "path": cfgPath,
				}))
			}
			if err := config.Save(cfgPath, file); err != nil {
				return a.fail(cmd, risk.Write, annotateConfigWrite(cfgPath, err))
			}
			return a.ok(cmd, map[string]any{
				"profile":     name,
				"config_path": cfgPath,
				"base_url":    file.BaseURL,
				"username":    file.Username,
			})
		},
	}
	cmd.Flags().StringVar(&baseURL, "base-url", "", "Admin base URL including /xxl-job-admin")
	cmd.Flags().StringVar(&username, "username", "", "default username for auth login")
	mark(cmd, risk.Write, "Set base_url/username on a named profile")
	return cmd
}

func annotateConfigWrite(path string, err error) error {
	if err == nil {
		return nil
	}
	if config.WriteUpBlocked(path) {
		return fmt.Errorf("%s: %w", config.ConfigWriteUpErrorHint(path, "en"), err)
	}
	return err
}
