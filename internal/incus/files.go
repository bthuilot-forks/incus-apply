package incus

import (
	"strconv"

	"github.com/abiosoft/incus-apply/internal/config"
)

// PushFiles will upload host files or specific content
// to files on the instance. For each file configured in
// [config.Resource.File], it will either write specified content
// or copy the content from a file on the host.
func (c client) PushFiles(res *config.Resource) error {
	for _, f := range res.Files {
		sourcePath := "-"
		stdin := []byte(f.Content)

		if f.SourcePath != "" {
			sourcePath = f.SourcePath
			stdin = nil
		}
		var flags []string
		if f.CreateDirectories {
			flags = append(flags, "-p")
		}

		if f.GID != 0 {
			flags = append(flags, "--gid", strconv.Itoa(f.GID))
		}
		if f.UID != 0 {
			flags = append(flags, "--uid", strconv.Itoa(f.UID))
		}
		if f.Mode != "" {
			flags = append(flags, "--mode", f.Mode)
		}

		args := c.instanceFilePushArgs(res, sourcePath, f.TargetPath, flags)
		result := c.runWithProgress(args, stdin, filePushProgressLabel(f.TargetPath))
		if result.Error != nil {
			return result.Error
		}
	}
	return nil

}

// instanceFilePushArgs builds the base argument slice for an `incus file push`
// command against an instance. To have incus read the file content from os.Stdin,
// use `-` as the source path.
//
// The instance is addressed as [remote:]name so that the file upload targets the
// correct remote server when one is configured.
//
//	args := c.instanceFilePushArgs(res, "/host-path/file.txt", "/instance-path/new-file.txt")
func (c client) instanceFilePushArgs(res *config.Resource, sourcePath, targetPath string, flags []string) []string {
	args := []string{"file", "push", sourcePath, res.QualifiedName() + "/" + targetPath}
	args = append(args, c.globalFlags...)
	args = c.appendProjectFlag(args, res.Project)
	return append(args, flags...)
}
