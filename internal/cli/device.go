package cli

import (
	"github.com/spf13/cobra"
)

func deviceCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "device",
		Short: "A device as a whole",
	}
	cmd.AddCommand(deviceResetCommand())
	return cmd
}

/*
deviceResetCommand resets a device as unplugging it would, and says whether it
came back (spec 088). The window asks before it resets; a command typed out by
name is the asking.
*/
func deviceResetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "reset <device>",
		Short: "Reset a device, as unplugging it and plugging it back in would",
		Long: "Reset a device, as unplugging it and plugging it back in would, then\n" +
			"put back what it was showing. For a cooler screen that has stopped\n" +
			"drawing. The cooler is the only device hotaru can reset.",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: deviceNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := client(cmd)
			if err != nil {
				return err
			}
			out, err := client.Reset(cmd.Context(), args[0])
			if err != nil {
				return quiet(err)
			}
			if asJSON(cmd) {
				return emit(cmd, out)
			}
			cmd.Println(out.Words())
			return nil
		},
	}
}

// deviceNames completes a device's name from the service's list.
func deviceNames(cmd *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	client, err := client(cmd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	found, err := client.Devices(cmd.Context())
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	names := make([]string, 0, len(found))
	for _, d := range found {
		names = append(names, d.Name)
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}
