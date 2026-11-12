package cmd

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/client"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/output"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
)

func (a *App) newExecutorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "executor",
		Aliases: []string{"group", "jobgroup"},
		Short:   "Executor group (jobgroup) list / save / update / remove / get",
		RunE:    helpOnly,
	}
	cmd.AddCommand(
		a.newExecutorListCmd(),
		a.newExecutorGetCmd(),
		a.newExecutorSaveCmd(),
		a.newExecutorUpdateCmd(),
		a.newExecutorRemoveCmd(),
	)
	return cmd
}

func (a *App) newExecutorListCmd() *cobra.Command {
	var start, length int
	var appname, title string
	cmd := &cobra.Command{
		Use:  "list",
		Long: "POST /jobgroup/pageList (form: start, length, appname, title).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireBase(cmd); err != nil {
				return err
			}
			form := url.Values{}
			form.Set("start", strconv.Itoa(start))
			form.Set("length", strconv.Itoa(length))
			form.Set("appname", appname)
			form.Set("title", title)
			if a.dryRun {
				return a.write(cmd, output.Envelope{
					OK: true, DryRun: true, Risk: risk.Read,
					Would: map[string]any{"action": "executor list", "path": "/jobgroup/pageList", "form": formToMap(form)},
				})
			}
			resp, err := a.doAuthed(cmd, client.Request{Method: "POST", Path: "/jobgroup/pageList", Form: form})
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			return a.finishAdmin(cmd, resp)
		},
	}
	cmd.Flags().IntVar(&start, "start", 0, "page offset")
	cmd.Flags().IntVar(&length, "length", 20, "page size")
	cmd.Flags().StringVar(&appname, "appname", "", "filter appname")
	cmd.Flags().StringVar(&title, "title", "", "filter title")
	mark(cmd, risk.Read, "List executor groups")
	return cmd
}

func (a *App) newExecutorGetCmd() *cobra.Command {
	var id int
	cmd := &cobra.Command{
		Use:  "get",
		Long: "POST /jobgroup/loadById (form: id). Includes addressList / registryList.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireBase(cmd); err != nil {
				return err
			}
			if id <= 0 {
				return a.fail(cmd, risk.Read, fmt.Errorf("--id is required"))
			}
			form := url.Values{}
			form.Set("id", strconv.Itoa(id))
			if a.dryRun {
				return a.write(cmd, output.Envelope{
					OK: true, DryRun: true, Risk: risk.Read,
					Would: map[string]any{"action": "executor get", "path": "/jobgroup/loadById", "form": formToMap(form)},
				})
			}
			resp, err := a.doAuthed(cmd, client.Request{Method: "POST", Path: "/jobgroup/loadById", Form: form})
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			return a.finishAdmin(cmd, resp)
		},
	}
	cmd.Flags().IntVar(&id, "id", 0, "executor group id (required)")
	_ = cmd.MarkFlagRequired("id")
	mark(cmd, risk.Read, "Load executor group by id")
	return cmd
}

func (a *App) newExecutorSaveCmd() *cobra.Command {
	var appname, title, addressList string
	var addressType int
	cmd := &cobra.Command{
		Use:  "save",
		Long: "POST /jobgroup/save. addressType: 0=auto registry, 1=manual addressList.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			form := url.Values{}
			form.Set("appname", appname)
			form.Set("title", title)
			form.Set("addressType", strconv.Itoa(addressType))
			form.Set("addressList", addressList)
			return a.runFormMut(cmd, "executor save", "/jobgroup/save", form, risk.Write)
		},
	}
	cmd.Flags().StringVar(&appname, "appname", "", "AppName (required, 4-64 chars)")
	cmd.Flags().StringVar(&title, "title", "", "title (required)")
	cmd.Flags().IntVar(&addressType, "address-type", 0, "0=auto, 1=manual")
	cmd.Flags().StringVar(&addressList, "address-list", "", "comma-separated addresses when address-type=1")
	_ = cmd.MarkFlagRequired("appname")
	_ = cmd.MarkFlagRequired("title")
	mark(cmd, risk.Write, "Create executor group")
	return cmd
}

func (a *App) newExecutorUpdateCmd() *cobra.Command {
	var id, addressType int
	var appname, title, addressList string
	cmd := &cobra.Command{
		Use:  "update",
		Long: "POST /jobgroup/update (form includes id).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if id <= 0 {
				return a.fail(cmd, risk.Write, fmt.Errorf("--id is required"))
			}
			form := url.Values{}
			form.Set("id", strconv.Itoa(id))
			form.Set("appname", appname)
			form.Set("title", title)
			form.Set("addressType", strconv.Itoa(addressType))
			form.Set("addressList", addressList)
			return a.runFormMut(cmd, "executor update", "/jobgroup/update", form, risk.Write)
		},
	}
	cmd.Flags().IntVar(&id, "id", 0, "group id (required)")
	cmd.Flags().StringVar(&appname, "appname", "", "AppName (required)")
	cmd.Flags().StringVar(&title, "title", "", "title (required)")
	cmd.Flags().IntVar(&addressType, "address-type", 0, "0=auto, 1=manual")
	cmd.Flags().StringVar(&addressList, "address-list", "", "comma-separated addresses when address-type=1")
	_ = cmd.MarkFlagRequired("id")
	_ = cmd.MarkFlagRequired("appname")
	_ = cmd.MarkFlagRequired("title")
	mark(cmd, risk.Write, "Update executor group")
	return cmd
}

func (a *App) newExecutorRemoveCmd() *cobra.Command {
	var id int
	cmd := &cobra.Command{
		Use:  "remove",
		Long: "POST /jobgroup/remove (form: id). High-risk; requires --yes.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if id <= 0 {
				return a.fail(cmd, risk.High, fmt.Errorf("--id is required"))
			}
			form := url.Values{}
			form.Set("id", strconv.Itoa(id))
			return a.runFormMut(cmd, "executor remove", "/jobgroup/remove", form, risk.High)
		},
	}
	cmd.Flags().IntVar(&id, "id", 0, "group id (required)")
	_ = cmd.MarkFlagRequired("id")
	mark(cmd, risk.High, "Remove executor group")
	return cmd
}

func (a *App) runFormMut(cmd *cobra.Command, action, path string, form url.Values, level string) error {
	if err := a.requireBase(cmd); err != nil {
		return err
	}
	would := map[string]any{
		"action": action,
		"method": "POST",
		"path":   path,
		"form":   formToMap(form),
		"url":    a.settings.BaseURL + path,
	}
	if level == risk.High {
		stop, err := a.gateHigh(cmd, action, would)
		if stop || err != nil {
			return err
		}
	} else {
		stop, err := a.gateWrite(cmd, action, would)
		if stop || err != nil {
			return err
		}
	}
	resp, err := a.doAuthed(cmd, client.Request{Method: "POST", Path: path, Form: form})
	if err != nil {
		return a.fail(cmd, level, err)
	}
	return a.finishAdmin(cmd, resp)
}
