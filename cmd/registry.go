package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/client"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/output"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
)

func (a *App) newRegistryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "registry",
		Short: "Executor registry nodes: list (via jobgroup) / remove (via /api/registryRemove)",
		RunE:  helpOnly,
	}
	cmd.AddCommand(a.newRegistryListCmd(), a.newRegistryRemoveCmd())
	return cmd
}

func (a *App) newRegistryListCmd() *cobra.Command {
	var groupID int
	var appname string
	cmd := &cobra.Command{
		Use:  "list",
		Long: "List registry addresses. Prefer --group-id (POST /jobgroup/loadById); or --appname filter on /jobgroup/pageList.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireBase(cmd); err != nil {
				return err
			}
			if a.dryRun {
				return a.write(cmd, output.Envelope{
					OK: true, DryRun: true, Risk: risk.Read,
					Would: map[string]any{"action": "registry list", "group_id": groupID, "appname": appname},
				})
			}
			if groupID > 0 {
				form := url.Values{}
				form.Set("id", strconv.Itoa(groupID))
				resp, err := a.doAuthed(cmd, client.Request{Method: "POST", Path: "/jobgroup/loadById", Form: form})
				if err != nil {
					return a.fail(cmd, risk.Read, err)
				}
				return a.finishAdmin(cmd, resp)
			}
			form := url.Values{}
			form.Set("start", "0")
			form.Set("length", "100")
			form.Set("appname", appname)
			form.Set("title", "")
			resp, err := a.doAuthed(cmd, client.Request{Method: "POST", Path: "/jobgroup/pageList", Form: form})
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			return a.finishAdmin(cmd, resp)
		},
	}
	cmd.Flags().IntVar(&groupID, "group-id", 0, "executor group id (loadById)")
	cmd.Flags().StringVar(&appname, "appname", "", "filter appname when listing groups")
	mark(cmd, risk.Read, "List executor registry addresses")
	return cmd
}

func (a *App) newRegistryRemoveCmd() *cobra.Command {
	var key, value, group string
	cmd := &cobra.Command{
		Use:  "remove",
		Long: "POST /api/registryRemove (JSON body; needs XXLJOB_ACCESS_TOKEN). High-risk; requires --yes.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireBase(cmd); err != nil {
				return err
			}
			key = strings.TrimSpace(key)
			value = strings.TrimSpace(value)
			if key == "" || value == "" {
				return a.fail(cmd, risk.High, fmt.Errorf("--key (appname) and --value (address) are required"))
			}
			if group == "" {
				group = "EXECUTOR"
			}
			body, _ := json.Marshal(map[string]string{
				"registryGroup": group,
				"registryKey":   key,
				"registryValue": value,
			})
			would := map[string]any{
				"action": "registry remove",
				"method": "POST",
				"path":   "/api/registryRemove",
				"body": map[string]string{
					"registryGroup": group,
					"registryKey":   key,
					"registryValue": value,
				},
				"note": "requires XXL-JOB-ACCESS-TOKEN header from env XXLJOB_ACCESS_TOKEN",
			}
			stop, err := a.gateHigh(cmd, "registry remove", would)
			if stop || err != nil {
				return err
			}
			if strings.TrimSpace(a.settings.AccessToken) == "" {
				return a.fail(cmd, risk.High, fmt.Errorf("XXLJOB_ACCESS_TOKEN required for /api/registryRemove"))
			}
			resp, err := a.client.Do(cmd.Context(), client.Request{
				Method: "POST",
				Path:   "/api/registryRemove",
				Body:   body,
			})
			if err != nil {
				return a.fail(cmd, risk.High, err)
			}
			return a.finishAdmin(cmd, resp)
		},
	}
	cmd.Flags().StringVar(&key, "key", "", "registryKey / appname (required)")
	cmd.Flags().StringVar(&value, "value", "", "registryValue / address e.g. http://ip:port (required)")
	cmd.Flags().StringVar(&group, "group", "EXECUTOR", "registryGroup (default EXECUTOR)")
	_ = cmd.MarkFlagRequired("key")
	_ = cmd.MarkFlagRequired("value")
	mark(cmd, risk.High, "Remove a registry node via remoting API")
	return cmd
}
