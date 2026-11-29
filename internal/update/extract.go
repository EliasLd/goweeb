package update

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"runtime"
	"strings"
)

// memberBase is the bare binary member name a release archive of
// the given flavor carries, without the Windows extension that
// extraction appends.
func memberBase(flavor Flavor) string {
	if flavor == FlavorCLI {
		return "goweeb-cli"
	}

	return "goweeb"
}

// memberName is the exact member name the archive carries on this
// platform: the member base with a Windows extension appended.
func memberName(member string) string {
	extension := ""

	if runtime.GOOS == "windows" {
		extension = ".exe"
	}

	return member + extension
}

// extractBinary stages the archive's single binary member to
// stagePath, with the archive format read off the asset URL.
func extractBinary(
	archivePath string,
	assetURL string,
	stagePath string,
	member string,
) error {
	if strings.HasSuffix(assetURL, ".zip") {
		return extractZIP(archivePath, stagePath, member)
	}

	return extractTAR(archivePath, stagePath, member)
}

// isFlatBinaryMember accepts only the expected flat binary member:
// a nested or relative directory member is an unexpected layout,
// and a traversal name is an attack.
func isFlatBinaryMember(name, member string) bool {
	if !strings.EqualFold(path.Base(name), memberName(member)) {
		return false
	}

	return path.Dir(name) == "."
}

// extractTAR walks a gzip/tar archive for its binary member.
func extractTAR(archivePath, stagePath, member string) error {
	wanted := memberName(member)

	file, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf(
			"failed to open the downloaded archive: %w",
			err,
		)
	}

	defer file.Close()

	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf(
			"failed to open the archive: %w",
			err,
		)
	}

	reader := tar.NewReader(gzipReader)

	found := false

	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return fmt.Errorf(
				"failed to read the archive: %w",
				err,
			)
		}

		if !header.FileInfo().Mode().IsRegular() ||
			!isFlatBinaryMember(header.Name, member) {
			continue
		}

		if found {
			return fmt.Errorf(
				"the archive carries several %s members",
				wanted,
			)
		}

		if header.Size <= 0 || header.Size > maxBinarySize {
			return fmt.Errorf(
				"the archive member %s carries an unusable size (%d)",
				header.Name,
				header.Size,
			)
		}

		if err := extractRegular(
			reader,
			stagePath,
			header.Size,
		); err != nil {
			return err
		}

		found = true
	}

	if !found {
		return fmt.Errorf(
			"the archive carries no %s binary",
			wanted,
		)
	}

	return nil
}

// extractZIP walks a zip archive for its binary member.
func extractZIP(archivePath, stagePath, member string) error {
	wanted := memberName(member)

	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf(
			"failed to open the archive: %w",
			err,
		)
	}

	defer reader.Close()

	found := false

	for _, entry := range reader.File {
		if !entry.FileInfo().Mode().IsRegular() ||
			!isFlatBinaryMember(entry.Name, member) {
			continue
		}

		if found {
			return fmt.Errorf(
				"the archive carries several %s members",
				wanted,
			)
		}

		if entry.UncompressedSize64 == 0 ||
			entry.UncompressedSize64 > uint64(maxBinarySize) {
			return fmt.Errorf(
				"the archive member %s carries an unusable size (%d)",
				entry.Name,
				entry.UncompressedSize64,
			)
		}

		source, err := entry.Open()
		if err != nil {
			return fmt.Errorf(
				"failed to open the archive member: %w",
				err,
			)
		}

		err = extractRegular(
			source,
			stagePath,
			int64(entry.UncompressedSize64),
		)

		source.Close()

		if err != nil {
			return err
		}

		found = true
	}

	if !found {
		return fmt.Errorf(
			"the archive carries no %s binary",
			wanted,
		)
	}

	return nil
}

// extractRegular copies one member to its staged path, executable
// and ready for the swap.
func extractRegular(
	reader io.Reader,
	stagePath string,
	size int64,
) error {
	out, err := os.OpenFile(
		stagePath,
		os.O_WRONLY|os.O_CREATE|os.O_TRUNC,
		0o644,
	)
	if err != nil {
		return fmt.Errorf(
			"failed to stage the replacement binary: %w",
			err,
		)
	}

	defer out.Close()

	written, err := io.Copy(out, reader)
	if err != nil {
		return fmt.Errorf(
			"failed to extract the binary: %w",
			err,
		)
	}

	if written != size {
		return fmt.Errorf(
			"the extraction ended early (%d of %d bytes)",
			written,
			size,
		)
	}

	return os.Chmod(stagePath, 0o755)
}
