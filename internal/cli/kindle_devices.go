package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/zlib"
	"github.com/spf13/cobra"
)

func loadKindleDeviceDraft() (zlib.KindleConfig, []zlib.KindleDevice, error) {
	cfg, err := config.LoadKindleDraft()
	if errors.Is(err, os.ErrNotExist) {
		return zlib.KindleConfig{}, []zlib.KindleDevice{}, nil
	}
	if err != nil {
		return cfg, nil, err
	}
	return cfg, cfg.DeviceDraft(), nil
}

func kindleDeviceIndex(devices []zlib.KindleDevice, key string) (int, error) {
	found := -1
	for i, d := range devices {
		if key == d.ID || key == d.Name {
			if found != -1 {
				return -1, errors.New("ambiguous Kindle device name or ID; rename the device")
			}
			found = i
		}
	}
	if found < 0 {
		return -1, errors.New("unknown Kindle device; run zlib kindle devices")
	}
	return found, nil
}

func newKindleDevicesCommand() *cobra.Command {
	list := &cobra.Command{Use: "devices", Short: "List and manage Kindle devices", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, ds, err := loadKindleDeviceDraft()
			if err != nil {
				return err
			}
			if jsonOut, _ := cmd.Flags().GetBool("json"); jsonOut {
				return printJSONTo(cmd.OutOrStdout(), ds)
			}
			if _, err := cfg.DeviceList(); err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "Check Kindle devices:", err)
			}
			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tNAME\tEMAIL\tDEFAULT")
			for _, d := range ds {
				fmt.Fprintf(w, "%s\t%s\t%s\t%t\n", bookCell(d.ID), bookCell(d.Name), bookCell(d.Email), d.Default)
			}
			return w.Flush()
		}}
	list.Flags().Bool("json", false, "Print devices as JSON")
	for _, action := range []string{"add", "edit", "remove"} {
		c := &cobra.Command{Use: action + " <name-or-id>", Short: strings.ToUpper(action[:1]) + action[1:] + " a Kindle device", Args: cobra.ExactArgs(1), RunE: changeKindleDevice}
		if action == "add" {
			c.Use = "add --name NAME --email ADDRESS"
			c.Args = cobra.NoArgs
		}
		if action == "edit" {
			c.Flags().Bool("reset-id", false, "Replace an invalid or duplicate ID with a new one")
		}
		if action != "remove" {
			c.Flags().String("name", "", "Unique display name")
			c.Flags().String("email", "", "Kindle email address")
			c.Flags().Bool("default", false, "Include in default sends (use --default=false to deselect)")
			if action == "add" {
				_ = c.MarkFlagRequired("name")
				_ = c.MarkFlagRequired("email")
			}
		}
		list.AddCommand(c)
	}
	return list
}

func changeKindleDevice(cmd *cobra.Command, args []string) error {
	cfg, ds, err := loadKindleDeviceDraft()
	if err != nil {
		return err
	}
	flags := cmd.Flags()
	i := len(ds)
	if cmd.Name() == "add" {
		ds = append(ds, zlib.KindleDevice{ID: zlib.NewKindleDeviceID(), Default: i == 0})
	} else {
		i, err = kindleDeviceIndex(ds, args[0])
		if err != nil {
			return err
		}
	}
	if cmd.Name() == "remove" {
		if len(ds) == 1 {
			return errors.New("cannot remove the last Kindle device; edit it instead")
		}
		ds = append(ds[:i], ds[i+1:]...)
	} else {
		resetID, _ := flags.GetBool("reset-id")
		if resetID {
			if !zlib.KindleDeviceIDNeedsRepair(ds, i) {
				return errors.New("cannot reset a valid, unique Kindle device ID")
			}
			ds[i].ID = zlib.NewKindleDeviceID()
		} else if !flags.Changed("name") && !flags.Changed("email") && !flags.Changed("default") {
			return &usageError{errors.New("specify --name, --email, --default or --reset-id")}
		}
		if flags.Changed("name") {
			v, _ := flags.GetString("name")
			ds[i].Name = strings.TrimSpace(v)
		}
		if flags.Changed("email") {
			v, _ := flags.GetString("email")
			ds[i].Email = strings.TrimSpace(v)
		}
		if flags.Changed("default") {
			ds[i].Default, _ = flags.GetBool("default")
		}
	}
	cfg.To, cfg.Devices = "", ds
	if err := config.SaveKindleConfig(cfg); err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), "Kindle devices saved.")
	return nil
}

type kindleSelection struct {
	ids  []string
	keys []string
	all  bool
}

func (s kindleSelection) specified() bool { return s.keys != nil || s.all || s.ids != nil }

func (s kindleSelection) resolve(cfg zlib.KindleConfig) (zlib.KindleConfig, error) {
	if s.keys == nil && !s.all {
		return cfg.SelectDevices(s.ids)
	}
	if s.all && s.keys != nil {
		return cfg, &usageError{errors.New("choose all Kindle devices or name specific ones")}
	}
	ds, err := cfg.DeviceList()
	if err != nil {
		return cfg, err
	}
	ids := make([]string, 0, len(ds))
	if s.all {
		for _, d := range ds {
			ids = append(ids, d.ID)
		}
	} else {
		for _, key := range s.keys {
			i, err := kindleDeviceIndex(ds, key)
			if err != nil {
				return cfg, err
			}
			ids = append(ids, ds[i].ID)
		}
	}
	return cfg.SelectDevices(ids)
}

func kindleFlags(cmd *cobra.Command, key, all string) kindleSelection {
	var s kindleSelection
	if cmd.Flags().Changed(key) {
		s.keys, _ = cmd.Flags().GetStringArray(key)
	}
	s.all, _ = cmd.Flags().GetBool(all)
	return s
}

func deviceNames(devices []zlib.KindleDevice) []string {
	names := make([]string, len(devices))
	for i, d := range devices {
		names[i] = d.Name
	}
	return names
}
