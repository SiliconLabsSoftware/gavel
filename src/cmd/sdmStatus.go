/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"bytes"
	"fmt"
	"os"

	"github.com/SiliconLabsSoftware/sdm/client-go/w_api"
	"github.com/SiliconLabsSoftware/sdm/client-go/w_rest"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

// sdmStatusCmd mirrors "sdm server status": query SDM and print its status.
var sdmStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Retrieves the status from the SDM server.",
	Long:  `Queries the Simplicity Device Manager server for its status, and prints it out.`,
	Run: func(cmd *cobra.Command, args []string) {
		status, err := w_rest.ServerStatus()
		if err != nil {
			fmt.Printf("%v Server is not running.\n", _e(w_go.EmojiFail))
			os.Exit(0)
		}
		sdmVersionCheck(status)
		fmt.Print(formatSdmServerStatus(status))
	},
}

func sdmVersionCheck(status *w_api.WingServerStatus) {
	if status.Version != w_api.Version {
		fmt.Printf("%v WARNING: Version mismatch: server is %v, client is %v\n", _e(w_go.EmojiOneWayStreet), status.Version, w_api.Version)
	}
}

func formatSdmServerStatus(s *w_api.WingServerStatus) string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "%s Version: %v\n", _e(w_go.EmojiRobot), s.Version)
	fmt.Fprintf(&b, "%s Feature level: %v\n", _e(w_go.EmojiPointRight), s.FeatureLevel)
	fmt.Fprintf(&b, "%s Server times:\n", _e(w_go.EmojiPointRight))
	fmt.Fprintf(&b, "  %s start ms: %v\n", _e(w_go.EmojiSubtree), s.StartTime.Milliseconds)
	fmt.Fprintf(&b, "  %s elapsed ms: %v\n", _e(w_go.EmojiSubtree), s.StartTime.ElapsedMs)
	fmt.Fprintf(&b, "  %s start iso: %v\n", _e(w_go.EmojiSubtree), s.StartTime.Iso)
	fmt.Fprintf(&b, "  %s start time: %v\n", _e(w_go.EmojiSubtree), s.StartTime.Time)

	fmt.Fprintf(&b, "%s Server process:\n", _e(w_go.EmojiPointRight))
	fmt.Fprintf(&b, "  %s url: %v\n", _e(w_go.EmojiSubtree), s.Process.Url)
	fmt.Fprintf(&b, "  %s log file: %v\n", _e(w_go.EmojiSubtree), s.Process.Logging)
	fmt.Fprintf(&b, "  %s process id: %v\n", _e(w_go.EmojiSubtree), s.Process.Pid)
	fmt.Fprintf(&b, "  %s platform: %v\n", _e(w_go.EmojiSubtree), s.Process.Platform)
	fmt.Fprintf(&b, "  %s architecture: %v\n", _e(w_go.EmojiSubtree), s.Process.Architecture)
	fmt.Fprintf(&b, "  %s work dir: %v\n", _e(w_go.EmojiSubtree), s.Process.WorkingDirectory)
	fmt.Fprintf(&b, "  %s command line: %v\n", _e(w_go.EmojiSubtree), s.Process.Argv)
	fmt.Fprintf(&b, "  %s local JSON: %v\n", _e(w_go.EmojiSubtree), s.Process.LocalPackageJson)
	fmt.Fprintf(&b, "  %s resources: %v\n", _e(w_go.EmojiSubtree), s.Process.ResourcesDirectory)

	fmt.Fprintf(&b, "%s Server memory:\n", _e(w_go.EmojiPointRight))
	fmt.Fprintf(&b, "  %s rss: %v\n", _e(w_go.EmojiSubtree), s.Memory.Rss)
	fmt.Fprintf(&b, "  %s total heap: %v\n", _e(w_go.EmojiSubtree), s.Memory.HeapTotal)
	fmt.Fprintf(&b, "  %s used heap: %v\n", _e(w_go.EmojiSubtree), s.Memory.HeapUsed)
	fmt.Fprintf(&b, "  %s external: %v\n", _e(w_go.EmojiSubtree), s.Memory.External)
	fmt.Fprintf(&b, "  %s array buffers: %v\n", _e(w_go.EmojiSubtree), s.Memory.ArrayBuffers)
	return b.String()
}

func init() {
	sdmCmd.AddCommand(sdmStatusCmd)
}
